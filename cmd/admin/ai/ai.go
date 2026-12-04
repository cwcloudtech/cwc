package ai

import (
	"cwc/cmd/admin/ai/adapter"
	"cwc/cmd/ai/mcpserver"
	"cwc/cmd/ai/subscription"
	"cwc/cmd/ai/usage"

	"github.com/spf13/cobra"
)

var AiCmd = &cobra.Command{
	Use:   "ai",
	Short: "Admin AI management commands",
	Long:  `This command lets you manage AI adapters as an administrator`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	AiCmd.DisableFlagsInUseLine = true
	AiCmd.AddCommand(adapter.AdapterCmd)
	AiCmd.AddCommand(mcpserver.NewCmd("/admin/ai/mcp-servers", true))
	AiCmd.AddCommand(subscription.NewAdminCmd())
	AiCmd.AddCommand(subscription.NewProviderCmd())
	AiCmd.AddCommand(usage.NewAdminCmd())
}
