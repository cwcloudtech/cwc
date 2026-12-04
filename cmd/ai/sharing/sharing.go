// Package sharing builds the commands adapters and MCP servers have in common:
// their shares, their visibility, and their export/import as a JSON file.
package sharing

import (
	"cwc/cwai"
	"cwc/utils"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// Commands are the shares, share, unshare, visibility, export and import
// commands of the resources under base (e.g. /ai/mcp-servers); noun names
// one of them in the help ("MCP server"), listKey is the list of an export file.
func Commands(base, noun, listKey string) []*cobra.Command {
	return []*cobra.Command{shares(base, noun), share(base, noun), unshare(base, noun), visibility(base, noun),
		export(base, noun, nil), importCmd(base, noun, listKey)}
}

func idFlag(cmd *cobra.Command, id *string, noun string) {
	cmd.Flags().StringVarP(id, "id", "i", "", "The "+noun+" id")
	utils.ExitIfError(cmd.MarkFlagRequired("id"))
}

func shares(base, noun string) *cobra.Command {
	var id string
	var pretty bool
	cmd := &cobra.Command{
		Use:   "shares",
		Short: "List the users " + a(noun) + " is shared with",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", base+"/"+cwai.Path(id)+"/shares", nil)
			cwai.PrintList(cwai.Items(resp, "shares"), cwai.Cols("User ID:user_id", "Email:email", "Since:created_at"), pretty, "Not shared with anyone")
		},
	}
	idFlag(cmd, &id, noun)
	cmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

func share(base, noun string) *cobra.Command {
	var id, email string
	cmd := &cobra.Command{
		Use:   "share",
		Short: "Share " + a(noun) + " with a user (by email)",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("POST", base+"/"+cwai.Path(id)+"/shares", cwai.Object{"email": email})
			cwai.PrintMessage(resp, fmt.Sprintf("%s %s shared with %s", noun, id, email))
		},
	}
	idFlag(cmd, &id, noun)
	cmd.Flags().StringVarP(&email, "email", "e", "", "The email of the user")
	utils.ExitIfError(cmd.MarkFlagRequired("email"))
	return cmd
}

func unshare(base, noun string) *cobra.Command {
	var id, userId string
	cmd := &cobra.Command{
		Use:   "unshare",
		Short: "Stop sharing " + a(noun) + " with a user",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("DELETE", base+"/"+cwai.Path(id)+"/shares/"+cwai.Path(userId), nil)
			cwai.PrintMessage(resp, fmt.Sprintf("%s %s no longer shared with the user %s", noun, id, userId))
		},
	}
	idFlag(cmd, &id, noun)
	cmd.Flags().StringVarP(&userId, "user", "u", "", "The user id (see the shares command)")
	utils.ExitIfError(cmd.MarkFlagRequired("user"))
	return cmd
}

func visibility(base, noun string) *cobra.Command {
	var id string
	var public bool
	cmd := &cobra.Command{
		Use:   "visibility",
		Short: "Make " + a(noun) + " public (every CWAI user) or private (its owner and shares)",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("PUT", base+"/"+cwai.Path(id)+"/visibility", cwai.Object{"is_public": public})
			cwai.PrintMessage(resp, fmt.Sprintf("%s %s is now %s", noun, id, map[bool]string{true: "public", false: "private"}[public]))
		},
	}
	idFlag(cmd, &id, noun)
	cmd.Flags().BoolVar(&public, "public", false, "Public (--public) or private (--public=false)")
	utils.ExitIfError(cmd.MarkFlagRequired("public"))
	return cmd
}

// export writes the resources (all, or --ids) to a JSON file; extra adds flags
// and query parameters of its own (e.g. the subscriptions' tokens).
func export(base, noun string, extra func(cmd *cobra.Command, query map[string]string)) *cobra.Command {
	var ids []string
	var output string
	query := map[string]string{}
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export the " + noun + "s to a JSON file (to import them in another instance)",
		Run: func(cmd *cobra.Command, args []string) {
			query["ids"] = strings.Join(ids, ",")
			resp := cwai.MustCall("GET", base+"/export"+cwai.Query(query), nil)
			utils.ExitIfError(cwai.WriteFile(output, cwai.Object(resp)))
			if output != "" && output != "-" {
				fmt.Printf("Exported to %s\n", output)
			}
		},
	}
	cmd.Flags().StringSliceVar(&ids, "ids", nil, "Only these ids (comma-separated, optional)")
	cmd.Flags().StringVarP(&output, "output", "o", "-", "The JSON file to write (default: stdout)")
	if extra != nil {
		extra(cmd, query)
	}
	return cmd
}

// Export is the export command with extra flags/query parameters.
func Export(base, noun string, extra func(cmd *cobra.Command, query map[string]string)) *cobra.Command {
	return export(base, noun, extra)
}

func importCmd(base, noun, listKey string) *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import " + noun + "s from a JSON file made by export",
		Run: func(cmd *cobra.Command, args []string) {
			content, err := cwai.ReadFile(file)
			utils.ExitIfError(err)
			if _, ok := content[listKey].([]any); !ok {
				utils.ExitIfError(fmt.Errorf("%s has no \"%s\" list: is it a %s export?", file, listKey, noun))
			}
			resp := cwai.MustCall("POST", base+"/import", cwai.Object{listKey: content[listKey]})
			cwai.PrintObject(resp, true)
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "The JSON file (- for stdin)")
	utils.ExitIfError(cmd.MarkFlagRequired("file"))
	return cmd
}

// Import is the import command of another list key.
func Import(base, noun, listKey string) *cobra.Command { return importCmd(base, noun, listKey) }

// a is noun with its article: "an adapter", "an MCP server", "a subscription".
func a(noun string) string {
	if noun != "" && (strings.ContainsRune("aeiouAEIOU", rune(noun[0])) || strings.HasPrefix(noun, "MCP")) {
		return "an " + noun
	}
	return "a " + noun
}
