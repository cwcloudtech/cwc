//go:build !js

package user

import (
	"cwc/config"
	"cwc/utils"
	"fmt"
	"os"
	"strings"

	"k8s.io/client-go/tools/clientcmd"
)

func GetClusterIP() string {
	kubeConfigPath := config.GetDefaultKubeConfigPath()
	fmt.Println("Kube config path: ", kubeConfigPath)
	if utils.IsBlank(kubeConfigPath) {
		return ""
	}

	kubeConfig, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
	if err != nil {
		fmt.Printf("error getting Kubernetes config: %v\n", err)
		os.Exit(1)
	}

	host := kubeConfig.Host
	serverIP := strings.Split(strings.Split(host, "//")[1], ":")[0]

	return serverIP
}
