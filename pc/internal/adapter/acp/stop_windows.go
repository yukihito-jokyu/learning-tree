//go:build windows

package acp

import "os/exec"

// stopWithChildren は、Windows では ctx が止まったら命令のプロセスだけを止める（exec.CommandContext の既定）。
func stopWithChildren(*exec.Cmd) {}

// stopGroup は、Windows では何もしない（プロセスグループで止めない）。
func stopGroup(*exec.Cmd) error { return nil }
