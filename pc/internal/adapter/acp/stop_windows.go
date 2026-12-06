//go:build windows

package acp

import "os/exec"

// stopWithChildren は、Windows では ctx が止まったら部品のプロセスだけを止める（exec.CommandContext の既定）。
func stopWithChildren(*exec.Cmd) {}
