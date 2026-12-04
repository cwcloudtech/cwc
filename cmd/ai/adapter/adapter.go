package adapter

import (
	"cwc/cmd/ai/adapter/create"
	"cwc/cmd/ai/adapter/delete"
	"cwc/cmd/ai/adapter/ls"
	"cwc/cmd/ai/adapter/update"
	"cwc/cmd/ai/sharing"
	"cwc/cwai"

	"github.com/spf13/cobra"
)

var AdapterCmd = &cobra.Command{
	Use:   "adapter",
	Short: "See default and public external AI adapters and manage the ones created by you.",
	Long:  `This command lets you see default and public external AI adapters and manage the ones created by you.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	AdapterCmd.DisableFlagsInUseLine = true
	AdapterCmd.AddCommand(ls.LsCmd)
	AdapterCmd.AddCommand(create.CreateCmd)
	AdapterCmd.AddCommand(update.UpdateCmd)
	AdapterCmd.AddCommand(delete.DeleteCmd)
	AdapterCmd.AddCommand(sharedCmd())
	AdapterCmd.AddCommand(sharing.Commands("/ai/adapters", "adapter", "adapters")...)
}

// sharedCmd lists the external adapters other users shared with you.
func sharedCmd() *cobra.Command {
	var pretty bool
	cmd := &cobra.Command{
		Use:   "shared",
		Short: "List the external adapters shared with you",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", "/ai/adapters/shared", nil)
			cwai.PrintList(cwai.Items(resp, "results"), cwai.Cols("ID:id", "Name:name", "URL:url", "Owner ID:user_id", "Public:is_public"), pretty, "No adapters shared with you")
		},
	}
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}
