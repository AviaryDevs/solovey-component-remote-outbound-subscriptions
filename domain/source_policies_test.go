//go:build !minimal

package remote

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/AviaryDevs/solovey-host/subscriptions/canonical"
)

func TestHostFileSourceUsesTheAdmittedLocalPathWithoutTransport(t *testing.T) {
	name, err := filepath.Abs("source.fixture")
	if err != nil {
		t.Fatal(err)
	}
	options := FetchOptions{Parser: parserFixture(representationParser), Transport: fetchTransportFixture{}}
	calls := 0
	read := func(_ context.Context, path string, limit int64) ([]byte, error) {
		calls++
		if path != name || limit != MaxInlineSourceBytes {
			t.Fatal("file reader received a different path or budget")
		}
		return []byte(canonical.FormatSingBox), nil
	}
	fetched, err := FetchHostFileSource(context.Background(), name, options, read)
	if err != nil || len(fetched.Outbounds) != 1 || !fetched.Complete() {
		t.Fatalf("local source: fetched=%v, err=%v", fetched != nil, err)
	}
	for _, path := range []string{"", "relative.fixture", "//example.invalid/share", `\\example.invalid\share`} {
		if _, err := FetchHostFileSource(context.Background(), path, options, read); err != ErrSourceFilePathInvalid {
			t.Fatalf("inadmissible path returned %v", err)
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := FetchHostFileSource(ctx, name, options, read); err != context.Canceled {
		t.Fatalf("canceled read returned %v", err)
	}
	if calls != 1 {
		t.Fatalf("unadmitted or canceled read reached Platform: calls=%d", calls)
	}
	unreadable := func(context.Context, string, int64) ([]byte, error) {
		return nil, errors.New("private file detail")
	}
	if _, err := FetchHostFileSource(context.Background(), name, options, unreadable); err != ErrSourceFileRead {
		t.Fatalf("unexpected file error: %v", err)
	}
	invalid := func(context.Context, string, int64) ([]byte, error) {
		return []byte("invalid-source-fixture"), nil
	}
	if _, err := FetchHostFileSource(context.Background(), name, options, invalid); err != ErrSourceContentInvalid {
		t.Fatalf("invalid payload should disclose only the feature error, got %v", err)
	}
}

func TestHealthPolicyKeepsDefaultsBoundsAndCallerURLAdmission(t *testing.T) {
	const defaultURL = "https://www.gstatic.com/generate_204"
	calls := 0
	admit := func(raw string) error {
		calls++
		if raw != defaultURL {
			return errors.New("private URL detail")
		}
		return nil
	}
	raw, err := PrepareSourceHealthCheck([]byte(`{"enabled":true}`), admit)
	if err != nil || calls != 1 {
		t.Fatalf("enabled default admission: calls=%d, err=%v", calls, err)
	}
	policy, err := ParseSourceHealthCheck(raw)
	if err != nil || !policy.Enabled || policy.URL != defaultURL || policy.Interval != "10m" || policy.Timeout != "3s" {
		t.Fatalf("health defaults changed: %+v, %v", policy, err)
	}
	for _, input := range []string{
		`{"enabled":true,"url":"https://denied.example.invalid"}`,
		`{"enabled":true,"enabled":false}`, `{"enabled":null}`, `{"extra":true}`,
		`{"enabled":false,"interval":"59s"}`, `{"enabled":true,"timeout":"16s"}`,
	} {
		if _, err := PrepareSourceHealthCheck([]byte(input), admit); err != ErrSourceHealthCheck {
			t.Fatalf("policy rejection: %v", err)
		}
	}
	if _, err := PrepareSourceHealthCheck([]byte(`{"enabled":true}`), nil); err != ErrSourceHealthCheck {
		t.Fatalf("missing enabled admission: %v", err)
	}
	if _, err := PrepareSourceHealthCheck([]byte(`{"enabled":false}`), nil); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("malformed or disabled policy invoked URL admission: calls=%d", calls)
	}
}

func TestSourceHeaderShapeAndCallerAdmission(t *testing.T) {
	calls := 0
	admit := func(h http.Header) error {
		calls++
		for _, values := range h {
			if len(values) == 0 {
				return errors.New("header values are required by the transport")
			}
		}
		if h.Get("X-Source-Denied") != "" {
			return errors.New("private transport detail")
		}
		return nil
	}
	headers, err := ParseSourceHeaders([]byte(`{"x-provider":"source","x-variant":["a","b"]}`), admit)
	want := http.Header{"X-Provider": {"source"}, "X-Variant": {"a", "b"}}
	if err != nil || !reflect.DeepEqual(headers, want) {
		t.Fatalf("accepted header shape changed: %v", err)
	}
	for _, raw := range []string{
		`{"x-a":"first","X-A":"other"}`, `{"x-a":"first","x-a":"other"}`,
		`{"x-a":[null]}`, `{"x-a":null}`, `{"x-a":2}`, `{"x-source-denied":"fixture"}`,
	} {
		if value, err := ParseSourceHeaders([]byte(raw), admit); value != nil || err != ErrSourceHeadersInvalid {
			t.Fatalf("rejected headers must not return source data: %v", err)
		}
	}
	if calls != 3 {
		t.Fatalf("ambiguous header shape invoked caller admission: calls=%d", calls)
	}
}
