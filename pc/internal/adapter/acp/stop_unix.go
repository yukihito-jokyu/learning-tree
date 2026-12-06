//go:build !windows

package acp

import (
	"os/exec"
	"syscall"
)

// stopWithChildren は、命令を新しいセッション（自分のプロセスグループ）で起動し、ctx が止まったらグループごと止めるようにする。
// 命令が起こした子のプロセス（Codex の app-server や、シェルの初期化が後ろに残したもの）も一緒に止めるため。
// セッションを分けて端末から切り離し、対話のシェル（-i）が端末を取りに行って止まらないようにする。
func stopWithChildren(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
