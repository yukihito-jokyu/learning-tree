//go:build windows

package agent

import "os/exec"

// Windows ではジョブオブジェクトで子のプロセスごと止める（U032 で確かめる）。基盤の検証では親だけを止める。
func setProcessGroup(*exec.Cmd) {}

func killProcessGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		cmd.Process.Kill()
	}
}
