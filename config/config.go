package config

import (
	"cwc/env"
	"cwc/utils"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strings"
)

func GetValueFromFile(content_file string, key string) string {
	lines := strings.Split(content_file, "\n")
	var requested_line string
	for i, line := range lines {
		if strings.HasPrefix(line, key+" =") {
			requested_line = lines[i]
		}
	}

	if utils.IsBlank(requested_line) {
		return ""
	}

	return strings.TrimSpace(strings.Split(requested_line, " = ")[1])
}

func GetConfigValue(key string, defaultValue string) string {
	trimedDefaultValue := strings.TrimSpace(defaultValue)
	if envValue := os.Getenv("CWC_" + strings.ToUpper(key)); utils.IsNotBlank(envValue) {
		return strings.TrimSpace(envValue)
	}

	if envValue := os.Getenv(strings.ToUpper(key)); strings.HasPrefix(key, "cwc_") && utils.IsNotBlank(envValue) {
		return strings.TrimSpace(envValue)
	}

	dirname, err := os.UserHomeDir()
	if nil != err {
		return trimedDefaultValue
	}

	config_path := fmt.Sprintf("%s/.cwc/config", dirname)
	content, err := os.ReadFile(config_path)
	if nil != err {
		return trimedDefaultValue
	}

	file_content := string(content)
	if value := GetValueFromFile(file_content, key); utils.IsNotBlank(value) {
		return value
	}

	return trimedDefaultValue
}

func GetDefaultRegion() string {
	return GetConfigValue("region", "fr-par")
}

func GetDefaultProvider() string {
	return GetConfigValue("provider", "")
}

func GetOpenAIBaseURL() string {
	return GetConfigValue("openai_base_url", "https://api.openai.com/v1")
}

func GetOpenAIAPIKey() string {
	return GetConfigValue("openai_api_key", "")
}

func GetOpenRouterBaseURL() string {
	return GetConfigValue("openrouter_base_url", "https://openrouter.ai/api/v1")
}

func GetOpenRouterAPIKey() string {
	return GetConfigValue("openrouter_api_key", "")
}

func GetDeepSeekBaseURL() string {
	return GetConfigValue("deepseek_base_url", "https://api.deepseek.com/v1")
}

func GetDeepSeekAPIKey() string {
	return GetConfigValue("deepseek_api_key", "")
}

func GetAnthropicBaseURL() string {
	return GetConfigValue("anthropic_base_url", "https://api.anthropic.com/v1")
}

func GetAnthropicAPIKey() string {
	return GetConfigValue("anthropic_api_key", "")
}

func GetGeminiBaseURL() string {
	return GetConfigValue("gemini_base_url", "https://generativelanguage.googleapis.com/v1beta")
}

func GetGeminiAPIKey() string {
	return GetConfigValue("gemini_api_key", "")
}

func GetMistralBaseURL() string {
	return GetConfigValue("mistral_base_url", "https://api.mistral.ai/v1")
}

func GetMistralAPIKey() string {
	return GetConfigValue("mistral_api_key", "")
}

// CWCloud (CWAI) is reached through its own prompt API (POST .../v1/ai/prompt
// with an X-Auth-Token), not an OpenAI-compatible endpoint; the base URL
// defaults to the full endpoint, which the client also tolerates as a host or
// /v1 root.
func GetCwcloudBaseURL() string {
	return GetConfigValue("cwcloud_base_url", "https://api.cwcloud.tech/v1/ai/prompt")
}

func GetCwcloudAPIKey() string {
	return GetConfigValue("cwcloud_api_key", "")
}

// litellm: a LiteLLM gateway (or any OpenAI / Anthropic compatible proxy) without
// OIDC, the optional API key being sent as Bearer. Env vars: CWC_LITELLM_<KEY>.
// The model comes from --model (default_ai_model), else litellm_model.

func GetLiteLLMStandard() string {
	return GetConfigValue("litellm_standard", "openai")
}

func GetLiteLLMBaseURL() string {
	return GetConfigValue("litellm_base_url", "")
}

// GetLiteLLMAPIKey returns the optional API key (never printed).
func GetLiteLLMAPIKey() string {
	return GetConfigValue("litellm_api_key", "")
}

func GetLiteLLMModel() string {
	return GetConfigValue("litellm_model", "")
}

// DisplayConfigValue returns the value to print for a config key: the litellm API key and the agent's own are never printed.
func DisplayConfigValue(key string, value string) string {
	if key = strings.TrimSpace(key); (key == "litellm_api_key" || key == "cli_ai_api_key" || maskCredentials && key == "cwc_secret_key") && strings.TrimSpace(value) != "" {
		return "*******"
	}
	return value
}

// litellm-oidc-pkjwt: an AI gateway (e.g. LiteLLM) reached with an OIDC access
// token (client credentials + private_key_jwt). The credentials key
// (CWC_LITELLM_OIDC_PKJWT_CREDENTIALS_B64) holds a base64 PKCS#12 bundle or a
// credentials JSON (raw or base64), auto-detected; the standard is openai or
// anthropic.
func GetLiteLLMOIDCStandard() string {
	return GetConfigValue("litellm_oidc_pkjwt_standard", "openai")
}

func GetLiteLLMOIDCBaseURL() string {
	return GetConfigValue("litellm_oidc_pkjwt_base_url", "")
}

func GetLiteLLMOIDCTokenURL() string {
	return GetConfigValue("litellm_oidc_pkjwt_token_url", "")
}

func GetLiteLLMOIDCCredentialsB64() string {
	return GetConfigValue("litellm_oidc_pkjwt_credentials_b64", "")
}

func GetLiteLLMOIDCClientID() string {
	return GetConfigValue("litellm_oidc_pkjwt_client_id", "")
}

func GetLiteLLMOIDCKeyID() string {
	return GetConfigValue("litellm_oidc_pkjwt_key_id", "")
}

func GetLiteLLMOIDCP12Password() string {
	return GetConfigValue("litellm_oidc_pkjwt_p12_password", "")
}

func GetLiteLLMOIDCScopes() string {
	return GetConfigValue("litellm_oidc_pkjwt_scopes", "")
}

func GetDefaultAiProvider() string {
	return GetConfigValue("default_ai_provider", "openai")
}

func GetDefaultAiModel() string {
	return GetConfigValue("default_ai_model", "")
}

// GetCliAiAPIKey is the optional API key protecting the web agent and the MCP server (X-Api-Key header); the agent sends
// it to its MCP server too. Blank: no authentication.
func GetCliAiAPIKey() string {
	return GetConfigValue("cli_ai_api_key", "")
}

func GetAgentName() string {
	return GetConfigValue("web_agent_name", "cwc")
}

func GetGitLabBaseURL() string {
	return GetConfigValue("gitlab_base_url", "https://gitlab.com")
}

func GetGitLabToken() string {
	return GetConfigValue("gitlab_token", "")
}

func GetGitLabWebhookSecret() string {
	return GetConfigValue("gitlab_webhook_secret", "")
}

func GetDefaultKubeConfigPath() string {
	return GetConfigValue("kube_config_path", "")
}

func GetDefaultFormat() string {
	return GetConfigValue("format", "pretty")
}

func IsPrettyFormatExpected(pretty *bool) bool {
	return *pretty || GetDefaultFormat() == "pretty"
}

func GetDefaultEndpoint() string {
	return GetConfigValue("endpoint", env.API_URL)
}

func GetRepoURL() string {
	return GetConfigValue("repo_url", env.REPO_URL)
}

func GetRepoBranch() string {
	return GetConfigValue("repo_branch", env.BRANCH)
}

func GetDefaultHelmDirectory() string {
	return GetConfigValue("default_helm_dir", env.DIRECTORY)
}

func GetCorsEnabled() bool {
	return utils.IsTrue(GetConfigValue("cors_enabled", "false"))
}

func GetCorsAllowedOrigins() []string {
	var origins []string
	if err := json.Unmarshal([]byte(GetConfigValue("cors_allowed_origins", `["*"]`)), &origins); err != nil {
		return []string{"*"}
	}

	return origins
}

func SetValueToKeyInFile(file string, key string, value string) {
	dirname, err := os.UserHomeDir()
	utils.ExitIfError(err)

	file_path := fmt.Sprintf("%s/.cwc/%s", dirname, file)
	file_output, err := os.ReadFile(file_path)
	utils.ExitIfError(err)

	file_content := string(file_output)
	lines := strings.Split(file_content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, key+" =") {
			lines[i] = fmt.Sprintf("%s = %s", key, value)
		}
	}

	output := strings.Join(lines, "\n")
	err = os.WriteFile(file_path, []byte(output), fs.FileMode(0644))
	utils.ExitIfError(err)
}

func UpdateFileKeyValue(filename string, key string, value string) {
	dirname, err := os.UserHomeDir()
	utils.ExitIfError(err)

	cwc_path := fmt.Sprintf("%s/.cwc", dirname)
	file_path := fmt.Sprintf("%s/%s", cwc_path, filename)
	config_path := fmt.Sprintf("%s/config", cwc_path)

	if _, err := os.Stat(cwc_path); os.IsNotExist(err) {
		err := os.Mkdir(cwc_path, os.ModePerm)
		if nil != err {
			log.Fatal(err)
		}
		os.Create(file_path)
	} else {
		if _, err := os.Stat(file_path); os.IsNotExist(err) {
			os.Create(config_path)
		}
	}

	file_content, err := os.ReadFile(file_path)
	utils.ExitIfError(err)

	if utils.IsBlank(GetValueFromFile(string(file_content), key)) {
		config_file, err := os.OpenFile(file_path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		utils.ExitIfError(err)

		_, err = config_file.WriteString(fmt.Sprintf("%s = %s\n", key, value))
		utils.ExitIfError(err)
	} else {
		SetValueToKeyInFile(filename, key, value)
	}
}

func SetDefaultRegion(region string) {
	UpdateFileKeyValue("config", "region", region)
}

func SetDefaultFormat(format string) {
	UpdateFileKeyValue("config", "format", format)
}

func SetDefaultProvider(provider string) {
	UpdateFileKeyValue("config", "provider", provider)
}

func SetDefaultEndpoint(endpoint string) {
	UpdateFileKeyValue("config", "endpoint", endpoint)
}

func SetDefaultKubeConfigPath(path string) {
	UpdateFileKeyValue("config", "kube_config_path", path)
}

func GetUserToken() string {
	return GetConfigValue("cwc_secret_key", "")
}

func AddUserCredentials(access_key string, secret_key string) {
	UpdateFileKeyValue("config", "cwc_access_key", access_key)
	UpdateFileKeyValue("config", "cwc_secret_key", secret_key)
}
