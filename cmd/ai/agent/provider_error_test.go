package agent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// assertNoSecret fails when any secret shows up in the JSON form of the provider error or its terminal output.
func assertNoSecret(t *testing.T, pe *ProviderError, secrets ...string) {
	t.Helper()
	raw, _ := json.Marshal(pe)
	all := string(raw) + pe.Message + FormatProviderErrorDetails(pe)
	for _, secret := range secrets {
		if strings.Contains(all, secret) {
			t.Errorf("secret %q leaked in %s", secret, all)
		}
	}
}

func TestSecretNameAndPureMasking(t *testing.T) {
	for _, name := range []string{"api_key", "apiKey", "x-auth-token", "access_token", "password", "client_secret", "client_assertion", "Authorization", "key"} {
		if !SecretName(name) {
			t.Errorf("%s must be a secret name", name)
		}
	}
	for _, name := range []string{"max_tokens", "model", "client_assertion_type", "grant_type", "name"} {
		if SecretName(name) {
			t.Errorf("%s must not be a secret name", name)
		}
	}
	if got := maskURL("https://g.example.com/v1/models/m:generateContent?key=AIzaXYZ&alt=json"); got != "https://g.example.com/v1/models/m:generateContent?key=*******&alt=json" {
		t.Errorf("maskURL = %s", got)
	}
	body := `{"model":"m","max_tokens":10,"tools":[{"x":{"api_key":"k1"}}],"args":"{\"token\":\"t1\",\"q\":\"v\"}"}`
	want := `{"model":"m","max_tokens":10,"tools":[{"x":{"api_key":"*******"}}],"args":"{\"token\":\"*******\",\"q\":\"v\"}"}`
	if got := maskJSONFields(body); got != want {
		t.Errorf("maskJSONFields =\n%s\nwant\n%s", got, want)
	}
	header := http.Header{"Authorization": {"Bearer sk-abc"}, "X-Tenant": {"acme"}, "Content-Type": {"application/json"}}
	masked := maskHeaders(header, map[string]bool{"x-tenant": true}, collectSecrets(header))
	if masked["Authorization"] != "Bearer *******" || masked["X-Tenant"] != MaskedSecret || masked["Content-Type"] != "application/json" {
		t.Errorf("maskHeaders = %v", masked)
	}
}

func TestCurlCommandAndRawRequest(t *testing.T) {
	r := &ReproduceRequest{
		Method:  "POST",
		URL:     "https://api.example.com/v1/chat/completions",
		Headers: map[string]string{"Content-Type": "application/json", "Authorization": "Bearer *******"},
		Body:    `{"messages":[{"content":"it's"}]}`,
	}
	wantCurl := "curl -X POST 'https://api.example.com/v1/chat/completions' \\\n" +
		"  -H 'Authorization: Bearer *******' \\\n" +
		"  -H 'Content-Type: application/json' \\\n" +
		`  --data-raw '{"messages":[{"content":"it'\''s"}]}'`
	if got := CurlCommand(r); got != wantCurl {
		t.Errorf("CurlCommand =\n%s\nwant\n%s", got, wantCurl)
	}
	wantRaw := "POST https://api.example.com/v1/chat/completions\nAuthorization: Bearer *******\nContent-Type: application/json\n\n" + r.Body + "\n"
	if got := RawRequest(r); got != wantRaw {
		t.Errorf("RawRequest =\n%s", got)
	}
	if CurlCommand(nil) != "" || RawRequest(nil) != "" {
		t.Error("nil request must render nothing")
	}
}

// TestOpenAIModelErrorDetails: a 429 from an OpenAI-like provider carries the code, endpoint, step, masked body and
// the request as sent, API key, additional headers' values and tools payload secrets masked.
func TestOpenAIModelErrorDetails(t *testing.T) {
	resetAdditionalHeaders(t, `{"X-Gateway-Key":"gw-secret-123","X-Tenant":"comwork-tenant"}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gateway-Key") != "gw-secret-123" {
			t.Errorf("additional header not sent")
		}
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"Rate limit reached","api_key":"sk-echoed-key"}}`))
	}))
	defer srv.Close()

	agent := &LLMAgent{modelName: "gpt-4o", provider: "openai", httpClient: srv.Client(), apiKey: "sk-test-key-0001",
		providerBaseUrl: srv.URL + "/v1", secrets: []string{"sk-test-key-0001"}}
	_, err := agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{
		Model:    "gpt-4o",
		Messages: []OpenAIMessage{{Role: "user", Content: "list my projects"}, {Role: "tool", Content: `{"access_token":"tool-result-secret"}`}},
		Tools: []OpenAITool{{Type: "function", Function: OpenAIFunctionTool{Name: "run_cwc_command",
			Parameters: map[string]any{"type": "object", "x-auth": map[string]any{"api_key": "tool-def-secret"}}}}},
	})
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a *ProviderError", err)
	}
	if pe.HTTPCode != 429 || pe.Step != StepModel || pe.Endpoint != srv.URL+"/v1/chat/completions" || pe.TokenRequest != nil {
		t.Errorf("details = %+v", pe)
	}
	if !strings.Contains(pe.Body, "Rate limit reached") || !strings.Contains(pe.Body, `"api_key":"*******"`) {
		t.Errorf("body = %s", pe.Body)
	}
	req := pe.Request
	if req == nil || req.Method != "POST" || req.URL != srv.URL+"/v1/chat/completions" {
		t.Fatalf("request = %+v", req)
	}
	if req.Headers["Authorization"] != "Bearer *******" || req.Headers["X-Gateway-Key"] != MaskedSecret ||
		req.Headers["X-Tenant"] != MaskedSecret || req.Headers["Content-Type"] != "application/json" {
		t.Errorf("headers = %v", req.Headers)
	}
	if !strings.Contains(req.Body, `"model":"gpt-4o"`) || !strings.Contains(req.Body, "run_cwc_command") ||
		!strings.Contains(req.Body, `"api_key":"*******"`) || !strings.Contains(req.Body, `\"access_token\":\"*******\"`) {
		t.Errorf("body = %s", req.Body)
	}
	assertNoSecret(t, pe, "sk-test-key-0001", "gw-secret-123", "comwork-tenant", "tool-def-secret", "tool-result-secret", "sk-echoed-key")

	details := FormatProviderErrorDetails(pe)
	for _, want := range []string{"HTTP code: 429", "Endpoint:  " + srv.URL, "Step:      model", "\"message\": \"Rate limit reached\"",
		"curl -X POST '" + srv.URL + "/v1/chat/completions'", "-H 'Authorization: Bearer *******'", "--data-raw '{"} {
		if !strings.Contains(details, want) {
			t.Errorf("details miss %q:\n%s", want, details)
		}
	}
}

func TestAnthropicModelErrorMasksAPIKeyHeader(t *testing.T) {
	resetAdditionalHeaders(t, "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"bad"}}`))
	}))
	defer srv.Close()
	agent := &LLMAgent{modelName: "claude-haiku-4-5", provider: "anthropic", httpClient: srv.Client(), apiKey: "sk-ant-secret",
		providerBaseUrl: srv.URL + "/v1", secrets: []string{"sk-ant-secret"}}
	_, err := agent.callClaude(context.Background(), ClaudeRequest{Model: "claude-haiku-4-5", MaxTokens: 10, Messages: []ClaudeMessage{{Role: "user", Content: "x"}}})
	var pe *ProviderError
	if !errors.As(err, &pe) || pe.HTTPCode != 400 || pe.Request == nil {
		t.Fatalf("err = %v", err)
	}
	if pe.Request.Headers["X-Api-Key"] != MaskedSecret || pe.Request.Headers["Anthropic-Version"] != "2023-06-01" {
		t.Errorf("headers = %v", pe.Request.Headers)
	}
	assertNoSecret(t, pe, "sk-ant-secret")
}

func TestGeminiModelErrorMasksQueryKey(t *testing.T) {
	resetAdditionalHeaders(t, "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "AIza-gemini-secret" {
			t.Errorf("key not sent")
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":403,"message":"API key not valid"}}`))
	}))
	defer srv.Close()
	agent := &LLMAgent{modelName: "gemini-2.5-flash", provider: "google", httpClient: srv.Client(), apiKey: "AIza-gemini-secret",
		providerBaseUrl: srv.URL + "/v1beta", secrets: []string{"AIza-gemini-secret"}}
	_, err := agent.callGemini(context.Background(), GeminiGenerateContentRequest{Contents: []GeminiContent{{Role: "user", Parts: []GeminiPart{{Text: "x"}}}}})
	var pe *ProviderError
	if !errors.As(err, &pe) || pe.HTTPCode != 403 {
		t.Fatalf("err = %v", err)
	}
	wantURL := srv.URL + "/v1beta/models/gemini-2.5-flash:generateContent?key=*******"
	if pe.Endpoint != wantURL || pe.Request.URL != wantURL {
		t.Errorf("endpoint = %s, url = %s", pe.Endpoint, pe.Request.URL)
	}
	assertNoSecret(t, pe, "AIza-gemini-secret")
}

// TestNetworkErrorDetails: an unreachable provider gives no HTTP code, the network error as body and the request.
func TestNetworkErrorDetails(t *testing.T) {
	resetAdditionalHeaders(t, "")
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	base := srv.URL
	srv.Close()
	agent := &LLMAgent{modelName: "gemini-2.5-flash", provider: "google", httpClient: &http.Client{}, apiKey: "AIza-net-secret",
		providerBaseUrl: base, secrets: []string{"AIza-net-secret"}}
	_, err := agent.callGemini(context.Background(), GeminiGenerateContentRequest{Contents: []GeminiContent{{Role: "user", Parts: []GeminiPart{{Text: "x"}}}}})
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v", err)
	}
	if pe.HTTPCode != 0 || pe.Step != StepModel || pe.Body == "" || pe.Request == nil {
		t.Errorf("details = %+v", pe)
	}
	if !strings.Contains(FormatProviderErrorDetails(pe), "HTTP code: none (network error)") {
		t.Error("network error not shown")
	}
	assertNoSecret(t, pe, "AIza-net-secret")

	// OpenAI flavour through doLLM: same shape
	agent = &LLMAgent{modelName: "m", provider: "openai", httpClient: &http.Client{}, apiKey: "sk-net", providerBaseUrl: base, secrets: []string{"sk-net"}}
	_, err = agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "m", Messages: []OpenAIMessage{{Role: "user", Content: "x"}}})
	if !errors.As(err, &pe) || pe.HTTPCode != 0 || pe.Request.Headers["Authorization"] != "Bearer *******" {
		t.Fatalf("err = %v, details = %+v", err, pe)
	}
}

// TestOIDCTokenErrorDetails: the token endpoint refusing gives step token and a token_request with the assertion masked.
func TestOIDCTokenErrorDetails(t *testing.T) {
	resetAdditionalHeaders(t, `{"X-Gateway-Key":"gw-oidc-secret"}`)
	_, p12 := testP12(t, "p12-pass")
	var assertion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			t.Errorf("model must not be called, got %s", r.URL.Path)
			return
		}
		_ = r.ParseForm()
		assertion = r.Form.Get("client_assertion")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad assertion"}`))
	}))
	defer srv.Close()
	credentials := base64.StdEncoding.EncodeToString(p12)
	auth, err := newOIDCAuth(oidcSettings{TokenURL: srv.URL + "/token", Credentials: credentials, ClientID: "c", KeyID: "k", P12Password: "p12-pass"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	agent := &LLMAgent{modelName: "m", provider: LiteLLMOIDCProvider, standard: "openai", httpClient: srv.Client(),
		providerBaseUrl: oidcV1Root(srv.URL), oidc: auth, secrets: []string{credentials, "p12-pass"}}
	_, err = agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "m", Messages: []OpenAIMessage{{Role: "user", Content: "x"}}})
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "401 invalid_client: bad assertion") {
		t.Errorf("message = %s", err)
	}
	if pe.Step != StepToken || pe.HTTPCode != 401 || pe.Endpoint != srv.URL+"/token" || pe.Request != nil || pe.TokenRequest == nil {
		t.Fatalf("details = %+v", pe)
	}
	tr := pe.TokenRequest
	if tr.Form["client_assertion"] != MaskedSecret || tr.Form["grant_type"] != "client_credentials" || tr.Form["client_assertion_type"] != oidcAssertionType {
		t.Errorf("form = %v", tr.Form)
	}
	if !strings.Contains(tr.Body, "client_assertion=*******") || tr.Headers["Content-Type"] != "application/x-www-form-urlencoded" {
		t.Errorf("token request = %+v", tr)
	}
	if _, ok := tr.Headers["X-Gateway-Key"]; ok {
		t.Error("additional headers are not sent to the token endpoint")
	}
	if assertion == "" {
		t.Fatal("no assertion sent")
	}
	assertNoSecret(t, pe, assertion, credentials, "p12-pass")
	if !strings.Contains(FormatProviderErrorDetails(pe), "OIDC token request") {
		t.Error("token request label missing")
	}
}

// TestNonProviderFailureHasNoDetails: a configuration failure is not the provider's: no details.
func TestNonProviderFailureHasNoDetails(t *testing.T) {
	agent := &LLMAgent{modelName: "m", provider: "openai", httpClient: &http.Client{}}
	_, err := agent.ProcessConversationWithUsage([]AgentConversationMessage{{Role: "user", Message: "hi"}}, AgentSettings{})
	var pe *ProviderError
	if err == nil || errors.As(err, &pe) {
		t.Fatalf("err = %v, want a plain error", err)
	}
	if FormatProviderErrorDetails(nil) != "" {
		t.Error("nil details must be empty")
	}
}
