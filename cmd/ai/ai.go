package ai

import (
	"cwc/cmd/ai/adapter"
	"cwc/cmd/ai/budget"
	"cwc/cmd/ai/download"
	"cwc/cmd/ai/mcpserver"
	"cwc/cmd/ai/prompt"
	"cwc/cmd/ai/subscription"
	"cwc/cmd/ai/usage"

	"github.com/spf13/cobra"
)

var AiCmd = &cobra.Command{
	Use:   "ai",
	Short: "AI features and tools",
	Long:  `This command lets you call the AI agent, manage prompts, and more.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	AiCmd.DisableFlagsInUseLine = true
	AiCmd.AddCommand(adapter.AdapterCmd)
	AiCmd.AddCommand(prompt.PromptCmd)
	AiCmd.AddCommand(mcpserver.NewCmd("/ai/mcp-servers", false))
	AiCmd.AddCommand(subscription.NewUserCmd())
	AiCmd.AddCommand(budget.BudgetCmd)
	AiCmd.AddCommand(usage.NewUserCmd())
	AiCmd.AddCommand(download.DownloadCmd)
}
