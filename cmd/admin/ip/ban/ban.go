package ban

import (
	adminClient "cwc/admin"
	"cwc/handlers/admin"
	"cwc/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	ip     string
	reason string
	pretty bool = false
)

var BanCmd = &cobra.Command{
	Use:   "ban",
	Short: "Ban an IP address",
	Long: `Ban an IP address: every request from it is then refused with a 403.
Your own address and the addresses of admin accounts can't be banned.`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		response, err := c.BanIp(ip, true, reason)
		utils.ExitIfError(err)
		fmt.Printf("IP address %s successfully banned\n", response.Ip)
		admin.HandleGetIp(response, &pretty)
	},
}

func init() {
	BanCmd.Flags().StringVarP(&ip, "ip", "i", "", "The IP address")
	BanCmd.Flags().StringVarP(&reason, "reason", "r", "", "Why it is banned (optional)")
	BanCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	if err := BanCmd.MarkFlagRequired("ip"); nil != err {
		fmt.Println(err)
	}
}
