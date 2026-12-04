// Package usage is "cwc ai usage" (your tokens) and "cwc admin ai usage" (everybody's).
package usage

import (
	"cwc/cwai"
	"fmt"

	"github.com/spf13/cobra"
)

var recordCols = cwai.Cols("Date:created_at", "Adapter:adapter", "Prompt:prompt_tokens", "Completion:completion_tokens", "Total:total_tokens", "CID:cid")

type filter struct {
	from, to, adapter, groupBy, user string
	start, max                       int
	pretty                           bool
}

func (f *filter) flags(cmd *cobra.Command, paging bool) {
	cmd.Flags().StringVar(&f.from, "from", "", "From this date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&f.to, "to", "", "Up to this date (YYYY-MM-DD)")
	cmd.Flags().StringVarP(&f.adapter, "adapter", "a", "", "Only this adapter")
	cmd.Flags().BoolVarP(&f.pretty, "pretty", "p", false, "Pretty print the output (optional)")
	if paging {
		cmd.Flags().IntVarP(&f.start, "start", "s", 0, "Start index")
		cmd.Flags().IntVarP(&f.max, "max", "m", 20, "Maximum results (max 100)")
	}
}

func (f *filter) query(paging bool) string {
	q := map[string]string{"start_date": f.from, "end_date": f.to, "adapter": f.adapter}
	if paging {
		q["start_index"], q["max_results"] = fmt.Sprintf("%d", f.start), fmt.Sprintf("%d", f.max)
	}
	return cwai.Query(q)
}

func printRecords(resp cwai.Object, pretty bool) {
	if records, ok := resp["usage_records"].([]any); ok {
		cwai.PrintList(records, recordCols, pretty, "No usage")
		for _, k := range []string{"total", "total_tokens"} {
			if v, ok := resp[k]; ok {
				fmt.Printf("%s: %s\n", k, cwai.Cell(v))
			}
		}
		return
	}
	cwai.PrintObject(resp, pretty)
}

func summary(path string) *cobra.Command {
	f := &filter{}
	cmd := &cobra.Command{
		Use:   "summary",
		Short: "Sum up the tokens by day, week or month",
		Run: func(cmd *cobra.Command, args []string) {
			resp := cwai.MustCall("GET", path+cwai.Query(map[string]string{"start_date": f.from, "end_date": f.to, "group_by": f.groupBy}), nil)
			cwai.PrintObject(resp, f.pretty)
		},
	}
	cmd.Flags().StringVar(&f.from, "from", "", "From this date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&f.to, "to", "", "Up to this date (YYYY-MM-DD)")
	cmd.Flags().StringVarP(&f.groupBy, "group-by", "g", "day", "day, week or month")
	cmd.Flags().BoolVarP(&f.pretty, "pretty", "p", false, "Pretty print the output (optional)")
	return cmd
}

// NewUserCmd shows your tokens consumption.
func NewUserCmd() *cobra.Command {
	f := &filter{}
	cmd := &cobra.Command{
		Use:   "usage",
		Short: "Show your AI tokens consumption",
		Run: func(cmd *cobra.Command, args []string) {
			printRecords(cwai.MustCall("GET", "/ai/prompt/usage"+f.query(false), nil), f.pretty)
		},
	}
	f.flags(cmd, false)
	cmd.AddCommand(summary("/ai/prompt/usage/summary"))
	return cmd
}

// NewAdminCmd shows every user's tokens consumption, or one user's.
func NewAdminCmd() *cobra.Command {
	f := &filter{}
	cmd := &cobra.Command{
		Use:   "usage",
		Short: "Show the AI tokens consumption of every user (or one with --user)",
		Run: func(cmd *cobra.Command, args []string) {
			if f.user != "" {
				printRecords(cwai.MustCall("GET", "/admin/ai/prompt/usage/user/"+cwai.Path(f.user)+f.query(false), nil), f.pretty)
				return
			}
			printRecords(cwai.MustCall("GET", "/admin/ai/prompt/usage/all"+f.query(true), nil), f.pretty)
		},
	}
	f.flags(cmd, true)
	cmd.Flags().StringVarP(&f.user, "user", "u", "", "Only this user id")
	cmd.AddCommand(summary("/admin/ai/prompt/usage/summary"))
	return cmd
}
