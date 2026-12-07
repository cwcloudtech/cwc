package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
)

// additionalHeadersEnv is the optional environment variable holding a JSON object of extra headers
// ({"Name":"value",...}) added to every request to every AI provider (not to the OIDC token endpoint).
const additionalHeadersEnv = "AI_PROVIDER_ADDITIONAL_HEADERS"

// maxAdditionalHeaders is the maximum number of extra headers.
const maxAdditionalHeaders = 20

// protectedHeaders are set by the tool itself and can't be overridden (lower-case).
var protectedHeaders = map[string]bool{
	"authorization":     true,
	"x-api-key":         true,
	"x-goog-api-key":    true,
	"anthropic-version": true,
	"content-type":      true,
	"accept":            true,
	"x-auth-token":      true,
}

type additionalHeader struct {
	Name  string
	Value string
}

var (
	additionalHeadersOnce   sync.Once
	additionalHeadersCached []additionalHeader
	additionalHeadersErr    error
)

// loadAdditionalHeaders parses AI_PROVIDER_ADDITIONAL_HEADERS once (lazily, at the first AI call).
func loadAdditionalHeaders() ([]additionalHeader, error) {
	additionalHeadersOnce.Do(func() {
		additionalHeadersCached, additionalHeadersErr = parseAdditionalHeaders(os.Getenv(additionalHeadersEnv))
	})
	return additionalHeadersCached, additionalHeadersErr
}

// applyAdditionalHeaders adds the AI_PROVIDER_ADDITIONAL_HEADERS headers to a request to an AI provider.
func applyAdditionalHeaders(req *http.Request) error {
	headers, err := loadAdditionalHeaders()
	if err != nil {
		return err
	}
	for _, h := range headers {
		req.Header.Set(h.Name, h.Value)
	}
	return nil
}

// parseAdditionalHeaders parses and validates the JSON object of extra headers. Blank = no header. Errors name
// the variable and the header name, never the values.
func parseAdditionalHeaders(raw string) ([]additionalHeader, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	invalid := fmt.Errorf("invalid %s: must be a JSON object of string values, e.g. {\"X-Tenant\":\"value\"}", additionalHeadersEnv)

	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, invalid
	}
	var headers []additionalHeader
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, invalid
		}
		name, _ := tok.(string)
		var rawValue json.RawMessage
		if err := dec.Decode(&rawValue); err != nil {
			return nil, invalid
		}
		var value string
		if err := json.Unmarshal(rawValue, &value); err != nil || bytes.Equal(rawValue, []byte("null")) {
			return nil, fmt.Errorf("invalid %s: the value of header %q must be a string", additionalHeadersEnv, name)
		}
		if !isHTTPToken(name) {
			return nil, fmt.Errorf("invalid %s: header name %q is not a valid HTTP header name", additionalHeadersEnv, name)
		}
		lower := strings.ToLower(name)
		if protectedHeaders[lower] {
			return nil, fmt.Errorf("invalid %s: header %q is set by the tool and can't be overridden", additionalHeadersEnv, name)
		}
		if seen[lower] {
			return nil, fmt.Errorf("invalid %s: duplicate header %q", additionalHeadersEnv, name)
		}
		if strings.ContainsAny(value, "\r\n\x00") {
			return nil, fmt.Errorf("invalid %s: the value of header %q must not contain CR, LF or NUL characters", additionalHeadersEnv, name)
		}
		seen[lower] = true
		headers = append(headers, additionalHeader{Name: name, Value: value})
		if len(headers) > maxAdditionalHeaders {
			return nil, fmt.Errorf("invalid %s: at most %d headers", additionalHeadersEnv, maxAdditionalHeaders)
		}
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return nil, invalid
	}
	if dec.More() { // trailing data after the object
		return nil, invalid
	}
	return headers, nil
}

// isHTTPToken reports whether s is an RFC 7230 token (a valid header field name).
func isHTTPToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0:
		default:
			return false
		}
	}
	return true
}
