package agent

// litellm provider (global/ai-instruct-4): a LiteLLM gateway, or any proxy speaking the OpenAI or the Anthropic
// API, without the OIDC authentication of litellm-oidc-pkjwt. The URL is built like litellm-oidc-pkjwt (the base
// URL + /v1 once, then /chat/completions or /messages), the bodies go through the existing OpenAI and Anthropic
// paths, and the optional API key is sent as "Authorization: Bearer <key>" for both standards (no Authorization
// header at all when it is empty). Any other authentication the gateway needs (x-litellm-api-key, a tenant
// header...) goes into AI_PROVIDER_ADDITIONAL_HEADERS. The API key is never printed.

import (
	"fmt"
	"strings"
)

const (
	litellmProvider          = "litellm"
	litellmStandardOpenAI    = "openai"
	litellmStandardAnthropic = "anthropic"
)

// parseLitellmStandard validates the litellm_standard setting: openai (the default, when empty) or anthropic.
func parseLitellmStandard(standard string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(standard)) {
	case "", litellmStandardOpenAI:
		return litellmStandardOpenAI, nil
	case litellmStandardAnthropic:
		return litellmStandardAnthropic, nil
	}
	return "", fmt.Errorf("invalid litellm_standard %q: expected openai or anthropic", standard)
}

// litellmV1BaseURL returns the gateway base URL ending with /v1 (never doubled), to which the OpenAI and Anthropic
// paths append /chat/completions or /messages. An empty base URL stays empty.
func litellmV1BaseURL(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" || strings.HasSuffix(base, "/v1") {
		return base
	}
	return base + "/v1"
}

// litellmAuthHeaders returns the authentication header of the litellm provider: "Authorization: Bearer <key>"
// for both standards, or no header at all when the key is empty.
func litellmAuthHeaders(apiKey string) map[string]string {
	headers := map[string]string{}
	if key := strings.TrimSpace(apiKey); key != "" {
		headers["Authorization"] = "Bearer " + key
	}
	return headers
}

// litellmSettingsError checks the settings the litellm provider needs: a known standard, a base URL and a model.
func litellmSettingsError(standard string, baseURL string, model string) error {
	if _, err := parseLitellmStandard(standard); err != nil {
		return err
	}
	if strings.TrimSpace(baseURL) == "" {
		return fmt.Errorf("litellm_base_url config is not set")
	}
	if strings.TrimSpace(model) == "" {
		return fmt.Errorf("litellm_model config is not set")
	}
	return nil
}
