//go:build !windows && !js

package user

import "syscall"

func helmInstallSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}
