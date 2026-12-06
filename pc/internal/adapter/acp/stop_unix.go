//go:build !windows

package acp

import (
	"os/exec"
	"syscall"
)

// stopWithChildren は、部品を自分のプロセスグループで起動し、ctx が止まったらグループごと止めるようにする。
// 部品が起こした子のプロセス（Codex の app-server など）も一緒に止めるため。
func stopWithChildren(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
