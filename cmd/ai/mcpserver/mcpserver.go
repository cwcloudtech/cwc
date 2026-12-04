// Package mcpserver is "cwc ai mcp-server" and "cwc admin ai mcp-server": the
// MCP servers whose tools the CWCloud AI assistant uses, whatever the AI
// subscription answering.
package mcpserver

import (
	"cwc/cmd/ai/sharing"
	"cwc/cwai"
	"cwc/utils"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

const noun = "MCP server"

var serverCols = cwai.Cols("ID:id", "Name:name", "URL:url", "Owner:owner.email", "Public:is_public", "Timeout:timeout")

// NewCmd builds the command over base (/ai/mcp-servers or /admin/ai/mcp-servers).
func NewCmd(base string, admin bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp-server",
		Short: "Manage the MCP servers of the AI assistant",
		Long: `Manage the MCP servers (streamable HTTP) whose tools the CWCloud AI assistant can use,
whatever the AI subscription answering. They're shared like the adapters.`,
		Run: func(cmd *cobra.Command, args []string) { cmd.Help() },
	}
	cmd.DisableFlagsInUseLine = true
	cmd.AddCommand(ls(base, admin), get(base), create(base, admin), update(base, admin), deleteCmd(base), tools(base))
	if !admin {
		cmd.AddCommand(activation(base, true), activation(base, false))
	}
	cmd.AddCommand(sharing.Commands(base, noun, "servers")...)
	return cmd
}

func ls(base string, admin bool) *cobra.Command {
	var pretty bool
	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List the MCP servers",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", base, nil)
			cwai.PrintList(cwai.Items(resp, "servers"), serverCols, pretty, "No MCP servers")
			if shared := cwai.Items(resp, "shared"); !admin && len(shared) > 0 {
				fmt.Println("\nShared with you (enable them to use their tools):")
				cwai.PrintList(shared, cwai.Cols("ID:id", "Name:name", "Host:host", "Owner:owner_email", "Managed:is_managed", "Enabled:enabled"), pretty, "")
			}
		},
	}
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

func get(base string) *cobra.Command {
	var id string
	var pretty bool
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Show an MCP server",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", base+"/"+cwai.Path(id), nil)
			server, _ := resp["server"].(map[string]any)
			cwai.PrintObject(server, pretty)
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The MCP server id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

// fields are the create/update flags.
type fields struct {
	name, url, username, password, userId string
	headers                               []string
	timeout                               int
	checkTls, public                      bool
}

func (f *fields) flags(cmd *cobra.Command, admin bool) {
	cmd.Flags().StringVarP(&f.name, "name", "n", "", "The name")
	cmd.Flags().StringVarP(&f.url, "url", "u", "", "The MCP endpoint (streamable HTTP), e.g. https://shop.example.com/v1/ai/mcp")
	cmd.Flags().StringVar(&f.username, "username", "", "Basic authentication username (optional)")
	cmd.Flags().StringVar(&f.password, "password", "", "Basic authentication password (optional, write-only)")
	cmd.Flags().StringArrayVarP(&f.headers, "header", "H", nil, "Header sent with every request, \"Name: value\" (repeatable), e.g. an API key")
	cmd.Flags().IntVarP(&f.timeout, "timeout", "t", 30, "Timeout in seconds (max 300)")
	cmd.Flags().BoolVar(&f.checkTls, "check-tls", true, "Check the TLS certificate")
	cmd.Flags().BoolVar(&f.public, "public", false, "Usable by every CWAI user")
	if admin {
		cmd.Flags().StringVar(&f.userId, "user-id", "", "The owner's user id (default: you, or the current owner on update)")
	}
}

// apply sets the changed flags (all of them on create) on the payload.
func (f *fields) apply(cmd *cobra.Command, payload cwai.Object, all bool) {
	changed := func(name string) bool { return all || cmd.Flags().Changed(name) }
	if changed("name") {
		payload["name"] = f.name
	}
	if changed("url") {
		payload["url"] = f.url
	}
	if cmd.Flags().Changed("username") {
		payload["username"] = f.username
	}
	if cmd.Flags().Changed("password") {
		payload["password"] = f.password
	}
	if changed("header") {
		headers, err := cwai.Headers(f.headers)
		utils.ExitIfError(err)
		payload["headers"] = headers
	}
	if changed("timeout") {
		payload["timeout"] = f.timeout
	}
	if changed("check-tls") {
		payload["check_tls"] = f.checkTls
	}
	if changed("public") {
		payload["is_public"] = f.public
	}
	if cmd.Flags().Lookup("user-id") != nil && cmd.Flags().Changed("user-id") {
		id, err := strconv.Atoi(f.userId)
		utils.ExitIfError(err)
		payload["user_id"] = id
	}
}

func create(base string, admin bool) *cobra.Command {
	f := &fields{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Add an MCP server",
		Run: func(cmd *cobra.Command, args []string) {
			payload := cwai.Object{}
			f.apply(cmd, payload, true)
			resp := cwai.MustCall("POST", base, payload)
			fmt.Printf("MCP server %v successfully created\n", resp["id"])
		},
	}
	f.flags(cmd, admin)
	utils.ExitIfError(cmd.MarkFlagRequired("name"))
	utils.ExitIfError(cmd.MarkFlagRequired("url"))
	return cmd
}

func update(base string, admin bool) *cobra.Command {
	f := &fields{}
	var id string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update an MCP server (only the flags given change; the password is kept unless given)",
		Run: func(cmd *cobra.Command, args []string) {
			current, _ := cwai.MustCall("GET", base+"/"+cwai.Path(id), nil)["server"].(map[string]any)
			payload := cwai.Object{}
			for _, k := range []string{"name", "url", "username", "headers", "timeout", "check_tls", "is_public"} {
				payload[k] = current[k]
			}
			if owner, ok := current["owner"].(map[string]any); ok && admin {
				payload["user_id"] = owner["id"]
			}
			f.apply(cmd, payload, false)
			resp := cwai.MustCall("PUT", base+"/"+cwai.Path(id), payload)
			cwai.PrintMessage(resp, "MCP server successfully updated")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The MCP server id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	f.flags(cmd, admin)
	return cmd
}

func deleteCmd(base string) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete an MCP server",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("DELETE", base+"/"+cwai.Path(id), nil)
			cwai.PrintMessage(resp, "MCP server successfully deleted")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The MCP server id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	return cmd
}

func tools(base string) *cobra.Command {
	var id string
	var pretty bool
	cmd := &cobra.Command{
		Use:   "tools",
		Short: "List the tools an MCP server offers (asks the server)",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", base+"/"+cwai.Path(id)+"/tools", nil)
			cwai.PrintList(cwai.Items(resp, "tools"), cwai.Cols("Name:name", "Description:description"), pretty, "No tools")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The MCP server id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

// activation is enable/disable: whether the assistant uses a server shared
// with you (yours are always used).
func activation(base string, enabled bool) *cobra.Command {
	var id string
	use, short := "enable", "Use the tools of an MCP server shared with you"
	if !enabled {
		use, short = "disable", "Stop using the tools of an MCP server shared with you"
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("PUT", base+"/"+cwai.Path(id)+"/activation", cwai.Object{"enabled": enabled})
			cwai.PrintMessage(resp, "MCP server activation successfully updated")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The MCP server id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	return cmd
}
