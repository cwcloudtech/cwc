package agent

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// resetAdditionalHeaders sets AI_PROVIDER_ADDITIONAL_HEADERS for the test and forces a new lazy parse.
func resetAdditionalHeaders(t *testing.T, value string) {
	t.Helper()
	t.Setenv(additionalHeadersEnv, value)
	additionalHeadersOnce = sync.Once{}
	t.Cleanup(func() { additionalHeadersOnce = sync.Once{} })
}

func TestParseAdditionalHeaders(t *testing.T) {
	for _, blank := range []string{"", "   ", "\n\t", "{}"} {
		headers, err := parseAdditionalHeaders(blank)
		if err != nil || len(headers) != 0 {
			t.Errorf("parse(%q) = %v, %v; want no header", blank, headers, err)
		}
	}

	headers, err := parseAdditionalHeaders(`{"X-Gateway-Key":"abc","X-Tenant":"comwork","X-Empty":""}`)
	if err != nil {
		t.Fatal(err)
	}
	want := []additionalHeader{{"X-Gateway-Key", "abc"}, {"X-Tenant", "comwork"}, {"X-Empty", ""}}
	if len(headers) != len(want) {
		t.Fatalf("headers = %v", headers)
	}
	for i := range want {
		if headers[i] != want[i] {
			t.Errorf("header %d = %v, want %v", i, headers[i], want[i])
		}
	}

	var many []string
	for i := 0; i < 21; i++ {
		many = append(many, `"X-H`+string(rune('a'+i))+`":"v"`)
	}

	cases := map[string]struct {
		raw     string
		errPart string
	}{
		"invalid json":        {`{"X-A":`, "must be a JSON object"},
		"not an object":       {`["X-A"]`, "must be a JSON object"},
		"trailing data":       {`{"X-A":"v"} {}`, "must be a JSON object"},
		"number value":        {`{"X-A":1}`, `"X-A" must be a string`},
		"null value":          {`{"X-A":null}`, `"X-A" must be a string`},
		"object value":        {`{"X-A":{"k":"v"}}`, `"X-A" must be a string`},
		"empty name":          {`{"":"v"}`, "not a valid HTTP header name"},
		"space in name":       {`{"X A":"v"}`, `"X A" is not a valid`},
		"colon in name":       {`{"X:A":"v"}`, "not a valid HTTP header name"},
		"CR in value":         {`{"X-A":"a\rb"}`, `"X-A" must not contain CR, LF`},
		"LF in value":         {`{"X-A":"a\nb"}`, `"X-A" must not contain CR, LF`},
		"exact duplicate":     {`{"X-A":"1","X-A":"2"}`, `duplicate header "X-A"`},
		"case duplicate":      {`{"X-A":"1","x-a":"2"}`, `duplicate header "x-a"`},
		"too many":            {"{" + strings.Join(many, ",") + "}", "at most 20 headers"},
		"authorization":       {`{"authorization":"Bearer x"}`, `"authorization" is set by the tool`},
		"x-api-key":           {`{"X-API-KEY":"x"}`, "can't be overridden"},
		"x-goog-api-key":      {`{"x-goog-api-key":"x"}`, "can't be overridden"},
		"anthropic-version":   {`{"Anthropic-Version":"x"}`, "can't be overridden"},
		"content-type":        {`{"content-type":"x"}`, "can't be overridden"},
		"accept":              {`{"ACCEPT":"x"}`, "can't be overridden"},
		"x-auth-token":        {`{"x-auth-token":"x"}`, "can't be overridden"},
		"secret value hidden": {`{"X-Secret":"top-secret","authorization":"top-secret"}`, "authorization"},
	}
	for name, c := range cases {
		_, err := parseAdditionalHeaders(c.raw)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, additionalHeadersEnv) || !strings.Contains(msg, c.errPart) {
			t.Errorf("%s: error %q, want it to name %s and contain %q", name, msg, additionalHeadersEnv, c.errPart)
		}
		if strings.Contains(msg, "top-secret") || strings.Contains(msg, "Bearer x") {
			t.Errorf("%s: error leaks a value: %q", name, msg)
		}
	}

	// 20 headers is the limit, not an error.
	if _, err := parseAdditionalHeaders("{" + strings.Join(many[:20], ",") + "}"); err != nil {
		t.Errorf("20 headers: %v", err)
	}
}

// TestAdditionalHeadersSentToProviders checks the extra headers reach an OpenAI and an Anthropic provider while
// the tool's own headers are kept.
func TestAdditionalHeadersSentToProviders(t *testing.T) {
	resetAdditionalHeaders(t, `{"X-Gateway-Key":"gw-secret","X-Tenant":"comwork"}`)

	seen := map[string]http.Header{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen[r.URL.Path] = r.Header.Clone()
		switch r.URL.Path {
		case "/chat/completions":
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
		case "/messages":
			_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	openai := &LLMAgent{provider: "openai", modelName: "m", httpClient: srv.Client(), apiKey: "sk-openai", providerBaseUrl: srv.URL}
	if _, err := openai.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "m"}); err != nil {
		t.Fatal(err)
	}
	anthropic := &LLMAgent{provider: "anthropic", modelName: "m", httpClient: srv.Client(), apiKey: "sk-ant", providerBaseUrl: srv.URL}
	if _, err := anthropic.callClaude(context.Background(), ClaudeRequest{Model: "m", MaxTokens: 10}); err != nil {
		t.Fatal(err)
	}

	for path, h := range seen {
		if h.Get("X-Gateway-Key") != "gw-secret" || h.Get("X-Tenant") != "comwork" {
			t.Errorf("%s: extra headers missing: %v", path, h)
		}
		if h.Get("Content-Type") != "application/json" {
			t.Errorf("%s: Content-Type = %q", path, h.Get("Content-Type"))
		}
	}
	if len(seen) != 2 {
		t.Fatalf("requests seen = %v", seen)
	}
	if got := seen["/chat/completions"].Get("Authorization"); got != "Bearer sk-openai" {
		t.Errorf("OpenAI Authorization = %q", got)
	}
	if got := seen["/messages"].Get("x-api-key"); got != "sk-ant" {
		t.Errorf("Anthropic x-api-key = %q", got)
	}
	if got := seen["/messages"].Get("anthropic-version"); got != "2023-06-01" {
		t.Errorf("Anthropic anthropic-version = %q", got)
	}
}

// TestAdditionalHeadersRefusedAtFirstCall checks an invalid variable fails the AI call without any request.
func TestAdditionalHeadersRefusedAtFirstCall(t *testing.T) {
	resetAdditionalHeaders(t, `{"Authorization":"Bearer stolen"}`)

	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
	defer srv.Close()

	agent := &LLMAgent{provider: "openai", modelName: "m", httpClient: srv.Client(), apiKey: "sk", providerBaseUrl: srv.URL}
	_, err := agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "m"})
	if err == nil || !strings.Contains(err.Error(), additionalHeadersEnv) || !strings.Contains(err.Error(), "Authorization") {
		t.Fatalf("error = %v", err)
	}
	if strings.Contains(err.Error(), "stolen") {
		t.Errorf("error leaks the value: %v", err)
	}
	if calls != 0 {
		t.Errorf("provider called %d times", calls)
	}
}

// TestAdditionalHeadersNotSentToOIDCTokenEndpoint checks the litellm-oidc-pkjwt token request stays as it is
// while the model request carries the extra headers.
func TestAdditionalHeadersNotSentToOIDCTokenEndpoint(t *testing.T) {
	resetAdditionalHeaders(t, `{"X-Gateway-Key":"gw-secret"}`)

	_, p12 := testP12(t, "pw")
	var tokenHeader, apiHeader http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			tokenHeader = r.Header.Clone()
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
		case "/v1/chat/completions":
			apiHeader = r.Header.Clone()
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	auth, err := newOIDCAuth(oidcSettings{
		BaseURL: srv.URL, TokenURL: srv.URL + "/token", Credentials: base64.StdEncoding.EncodeToString(p12),
		ClientID: "cid", KeyID: "kid", P12Password: "pw",
	}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	agent := &LLMAgent{modelName: "m", provider: LiteLLMOIDCProvider, standard: "openai", httpClient: srv.Client(),
		providerBaseUrl: oidcV1Root(srv.URL), oidc: auth}
	if _, err := agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "m"}); err != nil {
		t.Fatal(err)
	}
	if tokenHeader == nil || apiHeader == nil {
		t.Fatalf("token request %v, api request %v", tokenHeader, apiHeader)
	}
	if tokenHeader.Get("X-Gateway-Key") != "" {
		t.Errorf("extra header sent to the OIDC token endpoint")
	}
	if apiHeader.Get("X-Gateway-Key") != "gw-secret" || apiHeader.Get("Authorization") != "Bearer tok" {
		t.Errorf("model request headers = %v", apiHeader)
	}
}
