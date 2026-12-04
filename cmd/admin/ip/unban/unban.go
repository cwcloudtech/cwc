package unban

import (
	adminClient "cwc/admin"
	"cwc/handlers/admin"
	"cwc/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	ip     string
	pretty bool = false
)

var UnbanCmd = &cobra.Command{
	Use:   "unban",
	Short: "Unban an IP address",
	Long:  `Unban an IP address`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		response, err := c.BanIp(ip, false, "")
		utils.ExitIfError(err)
		fmt.Printf("IP address %s successfully unbanned\n", response.Ip)
		admin.HandleGetIp(response, &pretty)
	},
}

func init() {
	UnbanCmd.Flags().StringVarP(&ip, "ip", "i", "", "The IP address")
	UnbanCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	if err := UnbanCmd.MarkFlagRequired("ip"); nil != err {
		fmt.Println(err)
	}
}
