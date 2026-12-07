//go:build windows

package command

import (
	"os/exec"
	"syscall"
)

// createNoWindow は、Windows の CREATE_NO_WINDOW。窓の無いアプリから命令を動かすときに、黒い窓を出さない。
const createNoWindow = 0x08000000

// hideWindow は、命令の黒い窓を出さないようにする（nvidia-smi を起動のときに動かすため）。
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
