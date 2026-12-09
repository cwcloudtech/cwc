package web_agent

import (
	"bytes"
	"cwc/cmd/ai/agent"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeProcessor struct {
	result *agent.ConversationResult
	err    error
}

func (f fakeProcessor) ProcessConversationWithUsage([]agent.AgentConversationMessage, agent.AgentSettings) (*agent.ConversationResult, error) {
	return f.result, f.err
}

func post(t *testing.T, p processor) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"message":"hi"}`))
	handleWebAgentRequest(rec, req, p)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %s: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func TestWebAgentProviderErrorAnswers502WithDetails(t *testing.T) {
	providerErr := &agent.ProviderError{
		Message:  "OpenAI API error: rate limited",
		HTTPCode: 429,
		Endpoint: "https://api.openai.com/v1/chat/completions",
		Step:     agent.StepModel,
		Body:     `{"error":{"message":"Rate limit reached"}}`,
		Request: &agent.ReproduceRequest{Method: "POST", URL: "https://api.openai.com/v1/chat/completions",
			Headers: map[string]string{"Authorization": "Bearer *******"}, Body: `{"model":"gpt-4o"}`},
	}
	code, body := post(t, fakeProcessor{err: fmt.Errorf("wrapped: %w", providerErr)})
	if code != http.StatusBadGateway {
		t.Fatalf("code = %d", code)
	}
	if body["status"] != "ko" || body["message"] != "wrapped: OpenAI API error: rate limited" {
		t.Errorf("status/message = %v", body)
	}
	if usage, ok := body["usage"].(map[string]any); !ok || len(usage) != 0 {
		t.Errorf("usage = %v", body["usage"])
	}
	upstream := body["upstream"].(map[string]any)
	if upstream["http_code"] != float64(429) || upstream["endpoint"] != "https://api.openai.com/v1/chat/completions" ||
		upstream["step"] != "model" || upstream["body"] != `{"error":{"message":"Rate limit reached"}}` {
		t.Errorf("upstream = %v", upstream)
	}
	request := body["request"].(map[string]any)
	if request["method"] != "POST" || request["headers"].(map[string]any)["Authorization"] != "Bearer *******" || request["body"] != `{"model":"gpt-4o"}` {
		t.Errorf("request = %v", request)
	}
	if _, ok := body["token_request"]; ok {
		t.Error("token_request must be absent on a model failure")
	}
}

func TestWebAgentTokenErrorAndNetworkError(t *testing.T) {
	code, body := post(t, fakeProcessor{err: &agent.ProviderError{
		Message: "OIDC token request: dial tcp: connection refused", Endpoint: "https://idp/token", Step: agent.StepToken,
		Body: "dial tcp: connection refused",
		TokenRequest: &agent.ReproduceRequest{Method: "POST", URL: "https://idp/token", Body: "client_assertion=*******",
			Form: map[string]string{"client_assertion": "*******"}},
	}})
	if code != http.StatusBadGateway {
		t.Fatalf("code = %d", code)
	}
	upstream := body["upstream"].(map[string]any)
	if _, ok := upstream["http_code"]; ok || upstream["step"] != "token" {
		t.Errorf("upstream = %v (no http_code on a network error)", upstream)
	}
	if _, ok := body["request"]; ok {
		t.Error("request must be absent on a token failure")
	}
	tr := body["token_request"].(map[string]any)
	if tr["form"].(map[string]any)["client_assertion"] != "*******" {
		t.Errorf("token_request = %v", tr)
	}
}

func TestWebAgentOtherFailureUnchanged(t *testing.T) {
	code, body := post(t, fakeProcessor{err: errors.New("failed to initialize MCP client: refused")})
	if code != http.StatusInternalServerError || body["status"] != "error" || !strings.Contains(body["message"].(string), "MCP") {
		t.Errorf("code = %d body = %v", code, body)
	}
	for _, key := range []string{"upstream", "request", "token_request"} {
		if _, ok := body[key]; ok {
			t.Errorf("%s must be absent", key)
		}
	}

	code, body = post(t, fakeProcessor{result: &agent.ConversationResult{Response: "hello", Usage: &agent.TokenUsage{Total: 3}}})
	if code != http.StatusOK || body["status"] != "ok" {
		t.Errorf("code = %d body = %v", code, body)
	}
}
