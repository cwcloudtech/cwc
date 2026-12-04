package geo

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

var GeoCmd = &cobra.Command{
	Use:   "geo",
	Short: "Geolocate an IP address again",
	Long:  `Geolocate an IP address again (the previous geolocation is kept when the providers answer nothing)`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		response, err := c.RefreshIpGeo(ip)
		utils.ExitIfError(err)
		admin.HandleGetIp(response, &pretty)
	},
}

func init() {
	GeoCmd.Flags().StringVarP(&ip, "ip", "i", "", "The IP address")
	GeoCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
	if err := GeoCmd.MarkFlagRequired("ip"); nil != err {
		fmt.Println(err)
	}
}
