package agent

// Troubleshooting details on a failed AI provider call (global/ai-instruct-6, porting the global/ai-instruct-5
// masking of cwclock / uprodit). When the model or the OIDC token endpoint answers an error, or can't be reached,
// the agent returns a *ProviderError (read it with errors.As) carrying the provider's HTTP code (0 on a network
// error), the endpoint, the step (model or token), the provider's answer, and the request that failed as actually
// sent, ready to replay with curl, where EVERY secret is replaced by MaskedSecret: the credential headers
// (Authorization keeps its scheme: "Bearer *******"), every AI_PROVIDER_ADDITIONAL_HEADERS value, a key in the
// query string (Gemini ?key=), secret-named JSON fields in the body (tools payload, tool calls and results
// included), the configured API key / OIDC credentials / P12 password / Bearer / assertion wherever they appear,
// and the token form's client_assertion / client_secret.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// MaskedSecret replaces every secret of a request to reproduce.
const MaskedSecret = "*******"

// Steps of a provider call.
const (
	StepModel = "model"
	StepToken = "token"
)

// ReproduceRequest is a request as sent to the provider, with its secrets masked.
type ReproduceRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	// Form is the token request's form fields (masked), only for a token_request.
	Form map[string]string `json:"form,omitempty"`
}

// ProviderError is a failure of the AI provider (model or OIDC token endpoint): the details to troubleshoot it.
type ProviderError struct {
	Message  string // the error message, as before (secrets masked)
	HTTPCode int    // the provider's HTTP code, 0 on a network error
	Endpoint string // the URL called (secrets masked)
	Step     string // StepModel or StepToken
	Body     string // the provider's answer, or the network error (secrets masked)
	// Request is the model request that failed (step model); TokenRequest the OIDC token request (step token).
	Request      *ReproduceRequest
	TokenRequest *ReproduceRequest
}

func (e *ProviderError) Error() string { return e.Message }

// Reproduce returns the request that failed: the token request on a token failure, else the model request.
func (e *ProviderError) Reproduce() *ReproduceRequest {
	if e.TokenRequest != nil {
		return e.TokenRequest
	}
	return e.Request
}

// secretHeaders are the headers carrying a key, a token or a secret.
var secretHeaders = map[string]bool{
	"authorization": true, "proxy-authorization": true, "x-api-key": true, "x-goog-api-key": true,
	"api-key": true, "x-auth-token": true, "x-litellm-api-key": true, "cookie": true,
}

func secretHeader(name string) bool {
	return secretHeaders[strings.ToLower(strings.TrimSpace(name))]
}

// secretNames are the (lowercased, without - and _) field names of a secret; any name ending with one of
// secretSuffixes is one too.
var (
	secretNames = map[string]bool{
		"apikey": true, "key": true, "token": true, "secret": true, "password": true, "passwd": true,
		"authorization": true, "bearer": true, "assertion": true, "clientassertion": true,
		"credentials": true, "privatekey": true, "p12password": true, "cookie": true,
	}
	secretSuffixes = []string{"token", "secret", "password", "apikey", "privatekey"}
)

// SecretName reports whether a JSON field, a form field or a query parameter named name carries a secret
// (api_key, x-auth-token, access_token, client_secret, client_assertion...).
func SecretName(name string) bool {
	norm := strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(strings.TrimSpace(name)))
	if secretNames[norm] {
		return true
	}
	for _, suffix := range secretSuffixes {
		if strings.HasSuffix(norm, suffix) {
			return true
		}
	}
	return false
}

// collectSecrets returns every value to mask wherever it shows up: the given secrets plus the credential header
// values sent (and the value after their scheme, e.g. the Bearer token), longest first so a secret containing
// another is masked whole. Values shorter than 4 characters are ignored.
func collectSecrets(header http.Header, secrets ...string) []string {
	all := append([]string{}, secrets...)
	for name, values := range header {
		if !secretHeader(name) {
			continue
		}
		for _, value := range values {
			all = append(all, value)
			if _, rest, ok := strings.Cut(value, " "); ok {
				all = append(all, rest)
			}
		}
	}
	kept := make([]string, 0, len(all))
	seen := map[string]bool{}
	for _, secret := range all {
		if len(strings.TrimSpace(secret)) >= 4 && !seen[secret] {
			seen[secret] = true
			kept = append(kept, secret)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return len(kept[i]) > len(kept[j]) })
	return kept
}

// maskText replaces each secret (raw, query-escaped and JSON-escaped) by MaskedSecret.
func maskText(text string, secrets []string) string {
	for _, secret := range secrets {
		text = strings.ReplaceAll(text, secret, MaskedSecret)
		if escaped := url.QueryEscape(secret); escaped != secret {
			text = strings.ReplaceAll(text, escaped, MaskedSecret)
		}
		if quoted, err := json.Marshal(secret); err == nil {
			if escaped := string(quoted[1 : len(quoted)-1]); escaped != secret {
				text = strings.ReplaceAll(text, escaped, MaskedSecret)
			}
		}
	}
	return text
}

// maskPairs masks the value of each name=value pair of a query string or a form whose name is a secret, leaving
// the rest byte for byte.
func maskPairs(pairs string) string {
	parts := strings.Split(pairs, "&")
	for i, part := range parts {
		if name, _, ok := strings.Cut(part, "="); ok && SecretName(name) {
			parts[i] = name + "=" + MaskedSecret
		}
	}
	return strings.Join(parts, "&")
}

// maskURL masks a key in the query string (e.g. Gemini's ?key=).
func maskURL(raw string) string {
	base, query, ok := strings.Cut(raw, "?")
	if !ok {
		return raw
	}
	query, fragment, hasFragment := strings.Cut(query, "#")
	out := base + "?" + maskPairs(query)
	if hasFragment {
		out += "#" + fragment
	}
	return out
}

// jsonFields match a JSON string field "name": "value" at escaping depth 0 (the body itself), 1 (a JSON inside a
// string: tool call arguments, a tool result), 2 and 3 (a JSON inside one of those). Values with a quote or a
// backslash are left to the known-secret masking.
var jsonFields = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, 0, 4)
	for depth := 0; depth < 4; depth++ {
		q := regexp.QuoteMeta(strings.Repeat(`\`, (1<<depth)-1) + `"`)
		out = append(out, regexp.MustCompile(q+`([A-Za-z0-9_\-]{1,64})`+q+`(\s*:\s*)`+q+`([^"\\]*)`+q))
	}
	return out
}()

// maskJSONFields masks the string value of every field whose name is a secret's, leaving the body as sent
// otherwise (field order, spacing).
func maskJSONFields(body string) string {
	for _, field := range jsonFields {
		body = field.ReplaceAllStringFunc(body, func(match string) string {
			groups := field.FindStringSubmatchIndex(match)
			if !SecretName(match[groups[2]:groups[3]]) || groups[6] == groups[7] {
				return match
			}
			return match[:groups[6]] + MaskedSecret + match[groups[7]:]
		})
	}
	return body
}

// MaskBody masks a provider's answer or an error message: secret-named JSON fields and the known secrets.
func MaskBody(text string, secrets []string) string {
	return maskText(maskJSONFields(text), secrets)
}

// maskHeaders masks the credential headers (keeping their scheme), the headers named in extra (the additional
// headers, lower-case) and the known secrets in any other value.
func maskHeaders(header http.Header, extra map[string]bool, secrets []string) map[string]string {
	headers := map[string]string{}
	for name, values := range header {
		value := strings.Join(values, ", ")
		lower := strings.ToLower(name)
		switch {
		case secretHeader(lower):
			if scheme, _, ok := strings.Cut(value, " "); ok && !strings.ContainsAny(scheme, "=:") {
				value = scheme + " " + MaskedSecret
			} else {
				value = MaskedSecret
			}
		case extra[lower]:
			value = MaskedSecret
		default:
			value = maskText(value, secrets)
		}
		headers[name] = value
	}
	return headers
}

// MaskRequest is a model request (JSON body) as sent, with every secret masked.
func MaskRequest(method, rawURL string, header http.Header, body []byte, extra map[string]bool, secrets []string) *ReproduceRequest {
	return &ReproduceRequest{
		Method:  method,
		URL:     maskText(maskURL(rawURL), secrets),
		Headers: maskHeaders(header, extra, secrets),
		Body:    maskText(maskJSONFields(string(body)), secrets),
	}
}

// MaskTokenRequest is an OIDC token request (form body) as sent, with the client assertion / secret masked.
func MaskTokenRequest(method, rawURL string, header http.Header, body []byte, secrets []string) *ReproduceRequest {
	form := map[string]string{}
	if values, err := url.ParseQuery(string(body)); err == nil {
		for name, vals := range values {
			value := strings.Join(vals, ",")
			if SecretName(name) {
				value = MaskedSecret
			}
			form[name] = maskText(value, secrets)
		}
	}
	return &ReproduceRequest{
		Method:  method,
		URL:     maskText(maskURL(rawURL), secrets),
		Headers: maskHeaders(header, nil, secrets),
		Body:    maskText(maskPairs(string(body)), secrets),
		Form:    form,
	}
}

// shellQuote single-quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func sortedHeaderNames(headers map[string]string) []string {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// CurlCommand renders a request to reproduce as a curl command (headers sorted, single-quote escaped).
func CurlCommand(r *ReproduceRequest) string {
	if r == nil {
		return ""
	}
	method := r.Method
	if method == "" {
		method = http.MethodPost
	}
	var b strings.Builder
	b.WriteString("curl -X " + method + " " + shellQuote(r.URL))
	for _, name := range sortedHeaderNames(r.Headers) {
		b.WriteString(" \\\n  -H " + shellQuote(name+": "+r.Headers[name]))
	}
	if r.Body != "" {
		b.WriteString(" \\\n  --data-raw " + shellQuote(r.Body))
	}
	return b.String()
}

// RawRequest renders a request to reproduce as "METHOD URL", "Name: value" lines, a blank line and the body
// (for Postman).
func RawRequest(r *ReproduceRequest) string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(r.Method + " " + r.URL + "\n")
	for _, name := range sortedHeaderNames(r.Headers) {
		b.WriteString(name + ": " + r.Headers[name] + "\n")
	}
	if r.Body != "" {
		b.WriteString("\n" + r.Body + "\n")
	}
	return b.String()
}

// prettyBody pretty-prints a JSON body, or returns it as is.
func prettyBody(body string) string {
	var out bytes.Buffer
	if json.Indent(&out, []byte(strings.TrimSpace(body)), "", "  ") == nil {
		return out.String()
	}
	return body
}

// FormatProviderErrorDetails renders the troubleshooting details of a provider failure for the terminal: HTTP
// code, endpoint, step, the provider's answer (pretty-printed when JSON) and the curl command to reproduce it.
func FormatProviderErrorDetails(e *ProviderError) string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("--- AI provider troubleshooting ---\n")
	if e.HTTPCode > 0 {
		b.WriteString("HTTP code: " + strconv.Itoa(e.HTTPCode) + "\n")
	} else {
		b.WriteString("HTTP code: none (network error)\n")
	}
	b.WriteString("Endpoint:  " + e.Endpoint + "\n")
	b.WriteString("Step:      " + e.Step + "\n")
	if strings.TrimSpace(e.Body) != "" {
		b.WriteString("Response body:\n" + prettyBody(e.Body) + "\n")
	}
	if r := e.Reproduce(); r != nil {
		label := "model"
		if e.TokenRequest != nil {
			label = "OIDC token"
		}
		fmt.Fprintf(&b, "Request to reproduce (%s request, secrets masked as %s):\n", label, MaskedSecret)
		b.WriteString(CurlCommand(r) + "\n")
	}
	return b.String()
}
