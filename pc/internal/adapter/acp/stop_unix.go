//go:build !windows

package acp

import (
	"errors"
	"fmt"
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

// stopGroup は、終わった命令のプロセスグループに残ったもの（シェルの初期化が後ろに残したもの）を止める。
// 命令は自分のグループで起動している（stopWithChildren）ので、止まるのは命令が起こしたものだけ。残っていなければ何もしない。
func stopGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}

	// 残ったものが無いときは ESRCH になる。止めるものが無いだけなので、誤りにしない
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("kill group %d: %w", cmd.Process.Pid, err)
	}

	return nil
}
