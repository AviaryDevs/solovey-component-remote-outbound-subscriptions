//go:build !minimal

package remote

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/AviaryDevs/solovey-host/jsonvalue"
)

var ErrSourceHeadersInvalid = errors.New("SUBSCRIPTION_SOURCE_HEADERS_INVALID")

// ParseSourceHeaders decodes the source representation and applies the
// caller's fetch header policy without exposing credential values.
func ParseSourceHeaders(raw []byte, validateHeaders func(http.Header) error) (http.Header, error) {
	var fields map[string]json.RawMessage
	if len(raw) > 16<<10 || jsonvalue.StrictObject(raw) != nil || json.Unmarshal(raw, &fields) != nil {
		return nil, ErrSourceHeadersInvalid
	}
	headers := make(http.Header, len(fields))
	for name, value := range fields {
		key := http.CanonicalHeaderKey(name)
		if _, duplicate := headers[key]; duplicate {
			return nil, ErrSourceHeadersInvalid
		}
		var single string
		var multiple []string
		if json.Unmarshal(value, &single) == nil && string(value) != "null" {
			multiple = []string{single}
		} else {
			var entries []json.RawMessage
			if json.Unmarshal(value, &entries) != nil {
				return nil, ErrSourceHeadersInvalid
			}
			for _, entry := range entries {
				if string(entry) == "null" || json.Unmarshal(entry, &single) != nil {
					return nil, ErrSourceHeadersInvalid
				}
				multiple = append(multiple, single)
			}
		}
		headers[key] = multiple
	}
	if validateHeaders == nil || validateHeaders(headers) != nil {
		return nil, ErrSourceHeadersInvalid
	}
	return headers, nil
}
