# CWCloud CLI

👋 Welcome to cwc CLI!

<p align="center">
    <img src="./img/command-line.png"/> <br/>
</p>

This is a CLI written in go that will help you work with [CWCloud API](./README.md).  
It's pretty easy to ship into your IaC pipelines.

You'll find everything you need in [our documentation](https://www.cwcloud.tech/docs/tutorials/cli).

## Installation

Go check [this documentation](https://www.cwcloud.tech/docs/tutorials/cli/install) for installation instructions.

## Interface in the terminal

`cwc tui` goes through the projects, their instances and the monitors as in k9s (`?` gives the keys). Enter on a bucket lists its folders and files (`s` downloads one), and on a registry its images, then their digests and tags: the API reads them with the keys of the bucket or of the registry, and needs the version 4.0.40 (EE) or 4.0.27 (CE). With the credentials of an administrator, it uses the admin endpoints. The `tui` package is the same one as in the CLI of Gitness: change both. A new command is in it at once, and it's asked twice unless its last word is in `reads` (`tui/command.go`). It also works [in the browser](#in-the-browser).

## AI provider: LiteLLM

The `litellm` provider (`--provider litellm`, or `default_ai_provider`) calls a LiteLLM gateway, or any proxy speaking the OpenAI or the Anthropic API, without OIDC (see `litellm-oidc-pkjwt` below for a gateway behind an OIDC authorization server):

| Config key | Environment variable | Meaning |
| --- | --- | --- |
| `litellm_standard` | `CWC_LITELLM_STANDARD` | `openai` (default) or `anthropic`; anything else is refused |
| `litellm_base_url` | `CWC_LITELLM_BASE_URL` | the gateway root, e.g. `https://litellm.example.com` (required); `/v1` is added once, then `/chat/completions` (openai) or `/messages` (anthropic, with `anthropic-version`) |
| `litellm_api_key` | `CWC_LITELLM_API_KEY` | optional: sent as `Authorization: Bearer <key>` for both standards; when empty no `Authorization` header is sent. Never printed (`configure get`/`set` show `*******`) |
| `litellm_model` | `CWC_LITELLM_MODEL` | the model, required unless given with `--model` / `default_ai_model` |

```shell
export CWC_LITELLM_BASE_URL=https://litellm.example.com
export CWC_LITELLM_API_KEY=sk-...
export CWC_LITELLM_MODEL=gpt-4o-mini
cwc ai agent --provider litellm -p "..."
```

Any other authentication the gateway needs (`x-litellm-api-key`, a tenant header...) goes into `AI_PROVIDER_ADDITIONAL_HEADERS` (below).

## AI provider: extra headers and LiteLLM + OIDC + PKJWT

Optional extra HTTP headers for every request to every AI provider (OpenAI, Anthropic, Gemini, Mistral, DeepSeek, OpenRouter, CWCloud, LiteLLM, LiteLLM + OIDC + PKJWT), e.g. for a gateway or proxy in front of the model. They are not sent to the OIDC token endpoint:

```shell
export AI_PROVIDER_ADDITIONAL_HEADERS='{"X-Gateway-Key":"abc","X-Tenant":"comwork"}'
```

A JSON object of string values; at most 20 headers, valid header names (RFC 7230), no CR/LF in the values, no duplicates. The headers the CLI sets itself (`Authorization`, `x-api-key`, `x-goog-api-key`, `anthropic-version`, `Content-Type`, `Accept`, `X-Auth-Token`) can't be overridden. An invalid value fails the first AI call with an error naming the variable and the header (never the values).

With the `litellm-oidc-pkjwt` provider, `litellm_oidc_pkjwt_token_url` is optional: when it is empty there is no token request, the RS256 JWT signed with the credentials' private key (`aud` = `litellm_oidc_pkjwt_base_url`) is sent directly as `Authorization: Bearer`.

## API key of the web agent and of the MCP server

Since v1.21.5, an optional API key protects both the web agent and the MCP server. The same key is used on both sides, and the agent (`cwc ai agent` and `cwc ai web-agent`) always sends it to its MCP server:

```shell
export CWC_CLI_AI_API_KEY="your_key"
# or
cwc configure set cli_ai_api_key "your_key"
```

Clients send it in the `X-Api-Key` header (or as `Authorization: Bearer`), otherwise they get a `401`:

```shell
curl -X POST http://127.0.0.1:8081/ -H "X-Api-Key: $CWC_CLI_AI_API_KEY" -H "Content-Type: application/json" -d '{"message": "Hello"}'
```

* `/` and `/gitlab` ask for it, `/health` stays open. In GitLab, add `X-Api-Key` to the custom headers of the webhook.
* In [aristochat](https://www.cwcloud.tech/docs/tutorials/aristochat), give it in the agent's `headers`: `{"X-Api-Key": "your_key"}`.
* Without a key, nothing is authenticated. The key is sent with each request: put TLS in front.

## AI provider failures: troubleshooting details

When a call to the AI provider fails (the model or the OIDC token endpoint answered an error, or a network error / timeout), the agent reports, besides its error message, the provider's HTTP code (none on a network error), the endpoint called, the step (`model` or `token`), the provider's response body (or the network error) and the request that failed as actually sent (method, full URL, every header, the JSON body with the tools and the conversation), ready to replay with `curl`.

Every secret is written `*******`: `Authorization` (keeping its scheme: `Bearer *******`), `x-api-key`, `x-goog-api-key`, `X-Auth-Token`, every `AI_PROVIDER_ADDITIONAL_HEADERS` value, a key in the query string (Gemini `?key=`), secret-named JSON fields in the body and in the tools payload (`api_key`, `token`, `access_token`, `password`, `secret`, `authorization`...), the configured API key / OIDC credentials / P12 password / Bearer / signed assertion wherever they appear, and the token form's `client_assertion`.

* `cwc ai agent -p ...` (and `-i`): after the error, stderr gets the HTTP code, the endpoint, the step, the response body (pretty-printed when JSON) and the `curl -X POST '<url>' -H '...' --data-raw '<body>'` command (or the token request's).
* `cwc ai web-agent` (CWCloud external adapter protocol): a provider failure answers **HTTP 502** with the usual `status` (`ko`), `message` and `usage`, plus `upstream {http_code, endpoint, step, body}` and `request {method, url, headers, body}` — or `token_request {method, url, headers, body, form}` when the OIDC token call failed. Any other failure keeps the 500 `{"status":"error","message":...}` without details. The GitLab webhook (`/gitlab`) is unchanged: it only returns the error message, never the request.

```json
{
  "status": "ko",
  "message": "OpenAI API error: {\"error\":{\"message\":\"Rate limit reached\"}}",
  "usage": {},
  "upstream": {"http_code": 429, "endpoint": "https://api.openai.com/v1/chat/completions", "step": "model", "body": "{\"error\":{\"message\":\"Rate limit reached\"}}"},
  "request": {"method": "POST", "url": "https://api.openai.com/v1/chat/completions", "headers": {"Authorization": "Bearer *******", "Content-Type": "application/json"}, "body": "{\"model\":\"gpt-4o-mini\",\"messages\":[...],\"tools\":[...]}"}
}
```

## In the browser

Each release has a `cwc_<version>_js_wasm.tar.gz` archive (`cwc.wasm` and the `wasm_exec.js` of the same version of Go), used by the web cli of the CWCloud console. To build it yourself:

```shell
./web-mod.sh
GOOS=js GOARCH=wasm go build -modfile=.web/go.mod -trimpath -ldflags "-s -w" -o cwc.wasm .
```

The commands which need a computer (`login`, `bootstrap`, `ai agent`, `ai mcp`, `ai web-agent`) only explain why they aren't available there: put such code in the files built with `!js`.

`cwc tui` works there. go-tui, its library, doesn't compile for the browser: `web-mod.sh` makes a copy of it with `_go-tui/browser.go`. `tui/browser.go` says what the page gives to the interface, and `tui/machine.go` is for a real terminal.

## Where you can find this repository ?

* Main repo: https://gitness.cwcloud.tech/oss/cwcloud/cwc.git
* Github mirror: https://github.com/cwcloudtech/cwc.git

## Contributions

If you're interested in contributing to our project please check out [contributing section](./CONTRIBUTING.md).
