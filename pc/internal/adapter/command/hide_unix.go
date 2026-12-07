//go:build !windows

package command

import "os/exec"

// hideWindow は、Windows のほかでは何もしない（窓を開く命令が無い）。
func hideWindow(*exec.Cmd) {}
