//go:build windows

package command

import "os/exec"

// stopWithChildren は、Windows では ctx が止まったら命令のプロセスだけを止める（exec.CommandContext の既定）。
func stopWithChildren(*exec.Cmd) {}
