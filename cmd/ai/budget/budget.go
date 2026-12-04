// Package budget is "cwc ai budget": your monthly AI budget and what you consumed.
package budget

import (
	"cwc/cwai"
	"cwc/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	pretty    bool
	amount    float64
	unlimited bool
)

var BudgetCmd = &cobra.Command{
	Use:   "budget",
	Short: "Show your monthly AI budget and what you consumed this month",
	Run: func(cmd *cobra.Command, args []string) {
		cwai.PrintObject(cwai.MustCall("GET", "/ai/budget", nil), pretty)
	},
}

var setCmd = &cobra.Command{
	Use:   "set",
	Short: "Set your monthly AI budget (prompts are refused once it's consumed)",
	Run: func(cmd *cobra.Command, args []string) {
		var value any = amount
		switch {
		case unlimited:
			value = nil
		case !cmd.Flags().Changed("amount"):
			utils.ExitIfError(fmt.Errorf("give --amount or --unlimited"))
		}
		cwai.PrintObject(cwai.MustCall("PUT", "/ai/budget", cwai.Object{"monthly_budget": value}), true)
	},
}

func init() {
	BudgetCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	setCmd.Flags().Float64VarP(&amount, "amount", "a", 0, "The monthly budget, in the currency of the instance")
	setCmd.Flags().BoolVar(&unlimited, "unlimited", false, "Remove the limit")
	BudgetCmd.AddCommand(setCmd)
}
