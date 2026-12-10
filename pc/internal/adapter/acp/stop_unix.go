//go:build !windows

package acp

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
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

	// 残ったものが無いときは ESRCH になる。止めるものが無いだけなので、誤りにしない。
	// macOS では、ctx で止めたグループに、止まって引き取られる前のものしか残っていないと EPERM になる（#275 の試しで50回に5回）。
	// これも止めるものが無いだけなので、どの unix でも誤りにしない（人が決めた（2026-12-10、PR #277 の質問で答えた））
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if err != nil && !errors.Is(err, syscall.ESRCH) && !errors.Is(err, syscall.EPERM) {
		return fmt.Errorf("kill group %d: %w", cmd.Process.Pid, err)
	}

	return nil
}

// killDescendantGroups は、pid の子孫のプロセスを ps でたどり、子孫が入っているプロセスグループを止める。
// 部品が起こした命令は部品と別のプロセスグループで動き、部品のグループを止めても残るため（#8 の試し）。
// このアプリのプロセスグループは止めない。ps を読めなければ何もしない（部品のグループはこの後に止める）。
func killDescendantGroups(pid int) {
	out, err := exec.Command("ps", "-A", "-o", "pid=", "-o", "ppid=", "-o", "pgid=").Output()
	if err != nil {
		return
	}

	procs := map[int]psEntry{}

	for line := range strings.SplitSeq(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != psFields {
			continue
		}

		p, err1 := strconv.Atoi(f[0])
		pp, err2 := strconv.Atoi(f[1])
		pg, err3 := strconv.Atoi(f[2])

		if err1 == nil && err2 == nil && err3 == nil {
			procs[p] = psEntry{ppid: pp, pgid: pg}
		}
	}

	own := syscall.Getpgrp()
	groups := map[int]bool{}

	for p, info := range procs {
		if p != pid && descends(procs, p, pid) && info.pgid != own && info.pgid > 1 {
			groups[info.pgid] = true
		}
	}

	for g := range groups {
		_ = syscall.Kill(-g, syscall.SIGKILL) //nolint:errcheck // もう終わったグループは止められないが、止まっていれば足りる
	}
}

// psFields は、ps に出させる1行の列の数（プロセス・親・プロセスグループの番号）。
const psFields = 3

// psEntry は、ps の1行の親とプロセスグループ。
type psEntry struct{ ppid, pgid int }

// descends は、p の親をたどって ancestor に着くかを返す。輪にならないよう、たどる回数を ps の行の数までにする。
func descends(procs map[int]psEntry, p, ancestor int) bool {
	for range len(procs) {
		p = procs[p].ppid
		if p == ancestor {
			return true
		}

		if p <= 1 {
			return false
		}
	}

	return false
}
