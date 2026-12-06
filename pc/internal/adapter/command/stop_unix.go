//go:build !windows

package command

import (
	"os/exec"
	"syscall"
)

// stopWithChildren は、命令を自分のプロセスグループで起動し、ctx が止まったらグループごと止めるようにする。
// render が起こす headless の Chrome のように、命令が起こした子も一緒に止めるため（#9 の試し）。
func stopWithChildren(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
