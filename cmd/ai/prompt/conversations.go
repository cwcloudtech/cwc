package prompt

import (
	"cwc/cwai"
	"cwc/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var listCols = cwai.Cols("ID:id", "Title:title", "Created:created_at", "Updated:updated_at")

func searchCmd() *cobra.Command {
	var term string
	var start, max int
	var pretty bool
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search your conversations (prompt lists) by title",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", "/ai/prompt/list/search"+cwai.Query(map[string]string{
				"search": term, "start_index": fmt.Sprintf("%d", start), "max_results": fmt.Sprintf("%d", max)}), nil)
			cwai.PrintList(cwai.Items(resp, "prompt_lists"), listCols, pretty, "No conversations found")
		},
	}
	cmd.Flags().StringVarP(&term, "term", "t", "", "The text to find in the titles")
	utils.ExitIfError(cmd.MarkFlagRequired("term"))
	cmd.Flags().IntVarP(&start, "start", "s", 0, "Start index")
	cmd.Flags().IntVarP(&max, "max", "m", 20, "Maximum results (max 100)")
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

func renameCmd() *cobra.Command {
	var id, title string
	cmd := &cobra.Command{
		Use:   "rename",
		Short: "Rename a conversation (prompt list)",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("PUT", "/ai/prompt/list/"+cwai.Path(id), cwai.Object{"title": title})
			cwai.PrintMessage(resp, "Conversation successfully renamed")
		},
	}
	cmd.Flags().StringVarP(&id, "list", "l", "", "The list ID")
	cmd.Flags().StringVarP(&title, "title", "t", "", "The new title")
	utils.ExitIfError(cmd.MarkFlagRequired("list"))
	utils.ExitIfError(cmd.MarkFlagRequired("title"))
	return cmd
}

func deleteCmd() *cobra.Command {
	var id string
	var all bool
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a conversation (prompt list), or all of them with --all",
		Run: func(cmd *cobra.Command, args []string) {
			switch {
			case all && id == "":
				cwai.PrintMessage(cwai.MustCall("DELETE", "/ai/prompt/list/all", nil), "All your conversations were deleted")
			case !all && id != "":
				cwai.PrintMessage(cwai.MustCall("DELETE", "/ai/prompt/list/"+cwai.Path(id), nil), "Conversation successfully deleted")
			default:
				utils.ExitIfError(fmt.Errorf("give either --list or --all"))
			}
		},
	}
	cmd.Flags().StringVarP(&id, "list", "l", "", "The list ID")
	cmd.Flags().BoolVar(&all, "all", false, "Delete all your conversations")
	return cmd
}

func deleteMessageCmd() *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete-message",
		Short: "Delete one message (prompt) of a conversation",
		Run: func(cmd *cobra.Command, args []string) {
			cwai.PrintMessage(cwai.MustCall("DELETE", "/ai/prompt/"+cwai.Path(id), nil), "Message successfully deleted")
		},
	}
	cmd.Flags().StringVarP(&id, "id", "i", "", "The prompt ID (see the details command)")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
	return cmd
}

func init() {
	PromptCmd.AddCommand(searchCmd(), renameCmd(), deleteCmd(), deleteMessageCmd())
}
