// Package subscription is "cwc ai subscription" (the AI subscriptions you can
// prompt) and "cwc admin ai subscription" (managing them) with "cwc admin ai provider".
package subscription

import (
	"cwc/cmd/ai/sharing"
	"cwc/cwai"
	"cwc/utils"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

const base = "/admin/ai/subscriptions"

var subscriptionCols = cwai.Cols("ID:id", "Name:name", "Provider:provider", "Model:model", "Base URL:base_url", "Max tokens:max_tokens", "Position:position")

// NewUserCmd lists the AI subscriptions available to you.
func NewUserCmd() *cobra.Command {
	var pretty bool
	cmd := &cobra.Command{
		Use:   "subscription",
		Short: "List the AI subscriptions (models) you can prompt",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", "/ai/subscriptions", nil)
			cwai.PrintList(cwai.Items(resp, "subscriptions"), subscriptionCols, pretty, "No AI subscriptions")
		},
	}
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

// NewAdminCmd manages the AI subscriptions.
func NewAdminCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "subscription",
		Short: "Manage the AI subscriptions",
		Long: `Manage the AI subscriptions: the models CWAI answers with (OpenAI, Anthropic, Gemini, Mistral,
an OpenAI-compatible endpoint, LiteLLM, LiteLLM + OIDC + PKJWT...). The first one is the default.`,
		Run: func(cmd *cobra.Command, args []string) { cmd.Help() },
	}
	cmd.DisableFlagsInUseLine = true
	cmd.AddCommand(adminLs(), adminGet(), create(), update(), deleteCmd(), order(),
		sharing.Export(base, "subscription", func(c *cobra.Command, query map[string]string) {
			var tokens bool
			c.Flags().BoolVar(&tokens, "tokens", true, "Include the tokens and credentials (secrets!) - --tokens=false to leave them out")
			c.PreRun = func(*cobra.Command, []string) { query["include_tokens"] = fmt.Sprintf("%t", tokens) }
		}),
		sharing.Import(base, "subscription", "subscriptions"))
	return cmd
}

// NewProviderCmd lists the providers a subscription can use.
func NewProviderCmd() *cobra.Command {
	var pretty bool
	cmd := &cobra.Command{
		Use:   "provider",
		Short: "List the AI providers a subscription can use",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", "/admin/ai/providers", nil)
			cwai.PrintList(cwai.Items(resp, "providers"), cwai.Cols("Name:name", "Label:label", "Default URL:default_url", "Default model:default_model", "Models:models"), pretty, "No providers")
		},
	}
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

func adminLs() *cobra.Command {
	var pretty bool
	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List the AI subscriptions (by priority)",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", base, nil)
			cwai.PrintList(cwai.Items(resp, "subscriptions"), append(subscriptionCols, cwai.Column{Title: "Token", Field: "has_token"}), pretty, "No AI subscriptions")
		},
	}
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

func adminGet() *cobra.Command {
	var id string
	var pretty bool
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Show an AI subscription (never its token)",
		Run: func(cmd *cobra.Command, args []string) {
			sub, _ := cwai.MustCall("GET", base+"/"+cwai.Path(id), nil)["subscription"].(map[string]any)
			cwai.PrintObject(sub, pretty)
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The subscription id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

type fields struct {
	name, provider, baseUrl, model, token                                  string
	standard, tokenUrl, credentials, credentialsFile, clientId, keyId, pwd string
	scopes                                                                 string
	maxTokens                                                              int
}

func (f *fields) flags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&f.name, "name", "n", "", "The name (the adapter to prompt)")
	cmd.Flags().StringVar(&f.provider, "provider", "", "The provider (see cwc admin ai provider)")
	cmd.Flags().StringVar(&f.baseUrl, "base-url", "", "The API base URL (optional: the provider's)")
	cmd.Flags().StringVarP(&f.model, "model", "m", "", "The model (optional: the provider's)")
	cmd.Flags().IntVar(&f.maxTokens, "max-tokens", 0, "Max output tokens (optional)")
	cmd.Flags().StringVar(&f.token, "token", "", "The API key (write-only; kept on update when not given; optional for litellm)")
	cmd.Flags().StringVar(&f.standard, "standard", "", "litellm, litellm-oidc-pkjwt: the API standard, openai or anthropic")
	cmd.Flags().StringVar(&f.tokenUrl, "token-url", "", "litellm-oidc-pkjwt: the OIDC token endpoint")
	cmd.Flags().StringVar(&f.credentials, "credentials", "", "litellm-oidc-pkjwt: the credentials, base64 PKCS#12 bundle or JSON (write-only)")
	cmd.Flags().StringVar(&f.credentialsFile, "credentials-file", "", "litellm-oidc-pkjwt: read the credentials from a .p12 or JSON file")
	cmd.Flags().StringVar(&f.clientId, "client-id", "", "litellm-oidc-pkjwt: the client id (optional with a JSON credentials file)")
	cmd.Flags().StringVar(&f.keyId, "key-id", "", "litellm-oidc-pkjwt: the key id (kid) (optional with a JSON credentials file)")
	cmd.Flags().StringVar(&f.pwd, "p12-password", "", "litellm-oidc-pkjwt: the PKCS#12 password (write-only)")
	cmd.Flags().StringVar(&f.scopes, "scopes", "", "litellm-oidc-pkjwt: the scopes, space or comma separated (optional)")
}

func (f *fields) apply(cmd *cobra.Command, payload cwai.Object) {
	str := map[string]*string{"name": &f.name, "provider": &f.provider, "base-url": &f.baseUrl, "model": &f.model, "token": &f.token,
		"standard": &f.standard, "token-url": &f.tokenUrl, "credentials": &f.credentials, "client-id": &f.clientId,
		"key-id": &f.keyId, "p12-password": &f.pwd, "scopes": &f.scopes}
	for flag, v := range str {
		if cmd.Flags().Changed(flag) {
			payload[strings.ReplaceAll(flag, "-", "_")] = *v
		}
	}
	if cmd.Flags().Changed("max-tokens") {
		payload["max_tokens"] = f.maxTokens
	}
	if f.credentialsFile != "" {
		raw, err := os.ReadFile(f.credentialsFile)
		utils.ExitIfError(err)
		if trimmed := strings.TrimSpace(string(raw)); strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "-----BEGIN") {
			payload["credentials"] = trimmed
		} else {
			payload["credentials"] = base64.StdEncoding.EncodeToString(raw)
		}
	}
}

func create() *cobra.Command {
	f := &fields{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Add an AI subscription (it goes last in the priority)",
		Run: func(cmd *cobra.Command, args []string) {
			payload := cwai.Object{}
			f.apply(cmd, payload)
			resp := cwai.MustCall("POST", base, payload)
			cwai.PrintMessage(resp, "AI subscription successfully created")
		},
	}
	f.flags(cmd)
	utils.ExitIfError(cmd.MarkFlagRequired("name"))
	utils.ExitIfError(cmd.MarkFlagRequired("provider"))
	return cmd
}

func update() *cobra.Command {
	f := &fields{}
	var id string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update an AI subscription (only the flags given change; secrets are kept unless given)",
		Run: func(cmd *cobra.Command, args []string) {
			current, _ := cwai.MustCall("GET", base+"/"+cwai.Path(id), nil)["subscription"].(map[string]any)
			payload := cwai.Object{}
			for _, k := range []string{"name", "provider", "base_url", "model", "max_tokens", "standard", "token_url", "client_id", "key_id", "scopes"} {
				if v, ok := current[k]; ok && v != nil {
					payload[k] = v
				}
			}
			f.apply(cmd, payload)
			resp := cwai.MustCall("PUT", base+"/"+cwai.Path(id), payload)
			cwai.PrintMessage(resp, "AI subscription successfully updated")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The subscription id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	f.flags(cmd)
	return cmd
}

func deleteCmd() *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete an AI subscription",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("DELETE", base+"/"+cwai.Path(id), nil)
			cwai.PrintMessage(resp, "AI subscription successfully deleted")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The subscription id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	return cmd
}

func order() *cobra.Command {
	var ids []string
	cmd := &cobra.Command{
		Use:   "order",
		Short: "Set the priority of the AI subscriptions (the first one is the default)",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("PUT", base+"/order", cwai.Object{"ids": ids})
			cwai.PrintMessage(resp, "AI subscriptions successfully reordered")
		},
	}
	cmd.Flags().StringSliceVar(&ids, "ids", nil, "Every subscription id, from the highest priority to the lowest (comma-separated)")
	utils.ExitIfError(cmd.MarkFlagRequired("ids"))
	return cmd
}
