package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// setLitellmEnv isolates the config (empty HOME) and sets the litellm_* keys through the environment. The keys are
// set with the prefix of each CLI sharing this file (qwctl, edtctl, cwc): only the current one is read.
func setLitellmEnv(t *testing.T, values map[string]string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	resetAdditionalHeaders(t, "")
	for _, prefix := range []string{"QWCTL_", "EDTCTL_", "CWC_"} {
		for _, key := range []string{"STANDARD", "BASE_URL", "API_KEY", "MODEL"} {
			t.Setenv(prefix+"LITELLM_"+key, values[key])
		}
	}
}

// litellmFakeServer answers the OpenAI and Anthropic paths and records the request headers by path.
func litellmFakeServer(t *testing.T) (*httptest.Server, map[string]http.Header) {
	t.Helper()
	seen := map[string]http.Header{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen[r.URL.Path] = r.Header.Clone()
		switch r.URL.Path {
		case "/v1/chat/completions":
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
		case "/v1/messages":
			_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, seen
}

func TestParseLitellmStandard(t *testing.T) {
	for in, want := range map[string]string{"": "openai", "openai": "openai", " OpenAI ": "openai", "anthropic": "anthropic", "ANTHROPIC": "anthropic"} {
		got, err := parseLitellmStandard(in)
		if err != nil || got != want {
			t.Errorf("parseLitellmStandard(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := parseLitellmStandard("gemini"); err == nil || !strings.Contains(err.Error(), "litellm_standard") {
		t.Errorf("invalid standard accepted: %v", err)
	}
}

func TestLitellmV1BaseURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://gw.example.com":      "https://gw.example.com/v1",
		"https://gw.example.com/":     "https://gw.example.com/v1",
		"https://gw.example.com/v1":   "https://gw.example.com/v1",
		" https://gw.example.com/v1/": "https://gw.example.com/v1",
		"":                            "",
	} {
		if got := litellmV1BaseURL(in); got != want {
			t.Errorf("litellmV1BaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestLitellmOpenAIBearer checks the OpenAI standard: base + /v1/chat/completions (/v1 not doubled), the API key
// as Bearer and the extra headers.
func TestLitellmOpenAIBearer(t *testing.T) {
	srv, seen := litellmFakeServer(t)
	for _, base := range []string{srv.URL, srv.URL + "/v1/"} {
		setLitellmEnv(t, map[string]string{"BASE_URL": base, "API_KEY": "sk-litellm", "MODEL": "gpt-test"})
		resetAdditionalHeaders(t, `{"X-Tenant":"comwork"}`)

		agent := NewLLMAgent("", "", "litellm")
		if _, err := agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "gpt-test"}); err != nil {
			t.Fatalf("%s: %v", base, err)
		}
		h := seen["/v1/chat/completions"]
		if h == nil {
			t.Fatalf("%s: requests seen = %v", base, seen)
		}
		if got := h.Get("Authorization"); got != "Bearer sk-litellm" {
			t.Errorf("%s: Authorization = %q", base, got)
		}
		if h.Get("X-Tenant") != "comwork" {
			t.Errorf("%s: extra header missing: %v", base, h)
		}
		delete(seen, "/v1/chat/completions")
	}
}

// TestLitellmAnthropicBearer checks the Anthropic standard: base + /v1/messages, the API key as Bearer (no
// x-api-key) and anthropic-version.
func TestLitellmAnthropicBearer(t *testing.T) {
	srv, seen := litellmFakeServer(t)
	setLitellmEnv(t, map[string]string{"STANDARD": "anthropic", "BASE_URL": srv.URL, "API_KEY": "sk-litellm", "MODEL": "claude-test"})

	agent := NewLLMAgent("", "", "litellm")
	if _, err := agent.callClaude(context.Background(), ClaudeRequest{Model: "claude-test", MaxTokens: 10}); err != nil {
		t.Fatal(err)
	}
	h := seen["/v1/messages"]
	if h == nil {
		t.Fatalf("requests seen = %v", seen)
	}
	if got := h.Get("Authorization"); got != "Bearer sk-litellm" {
		t.Errorf("Authorization = %q", got)
	}
	if got := h.Get("x-api-key"); got != "" {
		t.Errorf("x-api-key = %q", got)
	}
	if got := h.Get("anthropic-version"); got != "2023-06-01" {
		t.Errorf("anthropic-version = %q", got)
	}
}

// TestLitellmNoKeyNoAuthorization checks that without an API key no Authorization (nor x-api-key) header is sent.
func TestLitellmNoKeyNoAuthorization(t *testing.T) {
	srv, seen := litellmFakeServer(t)

	setLitellmEnv(t, map[string]string{"BASE_URL": srv.URL, "MODEL": "gpt-test"})
	openai := NewLLMAgent("", "", "litellm")
	if _, err := openai.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "gpt-test"}); err != nil {
		t.Fatal(err)
	}

	setLitellmEnv(t, map[string]string{"STANDARD": "anthropic", "BASE_URL": srv.URL, "MODEL": "claude-test"})
	anthropic := NewLLMAgent("", "", "litellm")
	if _, err := anthropic.callClaude(context.Background(), ClaudeRequest{Model: "claude-test", MaxTokens: 10}); err != nil {
		t.Fatal(err)
	}

	if len(seen) != 2 {
		t.Fatalf("requests seen = %v", seen)
	}
	for path, h := range seen {
		if _, ok := h["Authorization"]; ok {
			t.Errorf("%s: Authorization sent: %q", path, h.Get("Authorization"))
		}
		if _, ok := h["X-Api-Key"]; ok {
			t.Errorf("%s: x-api-key sent", path)
		}
	}
}

// TestLitellmInvalidSettingsRefused checks an invalid standard, a missing base URL or a missing model fail the
// conversation without any request, and the API key never shows in the error.
func TestLitellmInvalidSettingsRefused(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
	defer srv.Close()

	for _, tc := range []struct {
		values map[string]string
		want   string
	}{
		{map[string]string{"STANDARD": "gemini", "BASE_URL": srv.URL, "API_KEY": "sk-secret", "MODEL": "m"}, "litellm_standard"},
		{map[string]string{"API_KEY": "sk-secret", "MODEL": "m"}, "litellm_base_url"},
		{map[string]string{"BASE_URL": srv.URL, "API_KEY": "sk-secret"}, "litellm_model"},
	} {
		setLitellmEnv(t, tc.values)
		agent := NewLLMAgent("", "", "litellm")
		_, err := agent.ProcessConversationWithUsage([]AgentConversationMessage{{Role: "user", Message: "hi"}}, AgentSettings{})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: error = %v, want %s", tc.values, err, tc.want)
			continue
		}
		if strings.Contains(err.Error(), "sk-secret") {
			t.Errorf("error leaks the API key: %v", err)
		}
	}
	if calls != 0 {
		t.Errorf("gateway called %d times", calls)
	}
}
