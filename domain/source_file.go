//go:build !minimal

package remote

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
)

var ErrSourceFilePathInvalid = errors.New("SUBSCRIPTION_SOURCE_FILE_PATH_INVALID")
var ErrSourceFileRead = errors.New("SUBSCRIPTION_SOURCE_FILE_READ_FAILED")

// A host file is an explicit local source. It does not participate in URL
// fetching, and a save never creates, replaces or removes the selected file.
func ValidateSourceFilePath(path string) error {
	if len(path) == 0 || len(path) > 4096 || strings.ContainsAny(path, "\x00\r\n") || !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return ErrSourceFilePathInvalid
	}
	return nil
}

// FetchHostFileSource collects an admitted local source through the caller's
// bounded file reader.
// It never consults the URL transport, and parser/OS errors stay private.
func FetchHostFileSource(ctx context.Context, path string, options FetchOptions, read func(context.Context, string, int64) ([]byte, error)) (*FetchedSubscription, error) {
	if err := ValidateSourceFilePath(path); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if read == nil {
		return nil, ErrSourceFileRead
	}
	raw, err := read(ctx, path, MaxInlineSourceBytes)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		return nil, ErrSourceFileRead
	}
	if len(raw) == 0 || len(raw) > MaxInlineSourceBytes {
		return nil, ErrSourceFileRead
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fetched, err := ParseFetchedSubscriptionWithOptionsContext(ctx, string(raw), options)
	if err != nil {
		// Parser errors may quote source data. File contents, paths and native
		// OS errors must not disclose credentials through refresh status.
		return nil, ErrSourceContentInvalid
	}
	return fetched, nil
}
