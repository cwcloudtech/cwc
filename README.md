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

## Where you can find this repository ?

* Main repo: https://gitlab.cwcloud.tech/oss/cwcloud/cwc.git
* Github mirror: https://github.com/comworkio/cwc.git
* Gitlab mirror: https://gitlab.com/ineumann/cwc.git

## Contributions

If you're interested in contributing to our project please check out [contributing section](./CONTRIBUTING.md).
