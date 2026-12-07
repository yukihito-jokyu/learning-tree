package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// machineWaitDelay は、命令を止めた後に、標準入出力が閉じるのを待つ上限。
	machineWaitDelay = time.Second
	// bytesPerMiB は、nvidia-smi が MiB で答える GPU のメモリをバイト数にするときの掛ける数。
	bytesPerMiB = 1 << 20
)

// errNoGPUMemory は、nvidia-smi の答えに GPU のメモリの欄が無いこと。
var errNoGPUMemory = errors.New("command: nvidia-smi gave no gpu memory")

var _ usecase.MachineClient = (*MachineClient)(nil)

// MachineClient は、この PC の性能を OS の命令で読む。macOS は sysctl、Windows は nvidia-smi を使う
// （設計書の判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」）。
type MachineClient struct {
	goos      string
	goarch    string
	sysctl    string
	nvidiaSMI string
	timeout   time.Duration
}

// NewMachineClient は MachineClient を作る。goos と goarch は動いている OS と中央処理装置の種類（runtime.GOOS と runtime.GOARCH）、
// sysctl と nvidiaSMI は命令の場所か名前、timeout は答えを待つ上限（設計書の5秒）。
func NewMachineClient(goos, goarch, sysctl, nvidiaSMI string, timeout time.Duration) *MachineClient {
	return &MachineClient{goos: goos, goarch: goarch, sysctl: sysctl, nvidiaSMI: nvidiaSMI, timeout: timeout}
}

// Spec は、macOS では sysctl の hw.memsize と machdep.cpu.brand_string でメモリと中央処理装置の名前を、
// Windows では nvidia-smi で1枚目の GPU の名前とメモリを読む。nvidia-smi が無ければ NVIDIA の GPU が無いものとする。
// timeout で答えなければ読めなかったものとして誤りを返す。
func (c *MachineClient) Spec(ctx context.Context) (*usecase.MachineSpec, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	spec := &usecase.MachineSpec{OS: c.goos, Arch: c.goarch}

	switch c.goos {
	case "darwin":
		out, err := runMachine(ctx, c.sysctl, "-n", "hw.memsize", "machdep.cpu.brand_string")
		if err != nil {
			return nil, fmt.Errorf("sysctl: %w", err)
		}

		if spec.MemoryBytes, spec.CPU, err = parseSysctl(out); err != nil {
			return nil, err
		}

	case "windows":
		out, err := runMachine(ctx, c.nvidiaSMI, "--query-gpu=name,memory.total", "--format=csv,noheader,nounits")
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return spec, nil // NVIDIA の GPU の無い PC には nvidia-smi も無い
		}

		if err != nil {
			return nil, fmt.Errorf("nvidia-smi: %w", err)
		}

		if spec.GPU, spec.VRAMBytes, err = parseNvidiaSMI(out); err != nil {
			return nil, err
		}
	}

	return spec, nil
}

// runMachine は、命令を動かして標準出力を返す。失敗したら標準エラーの最後の行を付ける。
func runMachine(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = machineWaitDelay
	hideWindow(cmd)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, lastTTSLine(stderr.Bytes()))
	}

	return out, nil
}

// parseSysctl は、sysctl -n の答え（1行目にメモリのバイト数、2行目に中央処理装置の名前）を読む。
func parseSysctl(out []byte) (int64, string, error) {
	memory, cpu, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")

	memoryBytes, err := strconv.ParseInt(strings.TrimSpace(memory), 10, 64)
	if err != nil {
		return 0, "", fmt.Errorf("parse hw.memsize %q: %w", memory, err)
	}

	return memoryBytes, strings.TrimSpace(cpu), nil
}

// parseNvidiaSMI は、nvidia-smi の CSV の答えの1行目（「名前, MiB」）を読む。行が無ければ GPU が無いものとする。
func parseNvidiaSMI(out []byte) (string, int64, error) {
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if line == "" {
		return "", 0, nil
	}

	name, memory, ok := strings.CutLast(line, ",")
	if !ok {
		return "", 0, fmt.Errorf("parse nvidia-smi %q: %w", line, errNoGPUMemory)
	}

	mib, err := strconv.ParseInt(strings.TrimSpace(memory), 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("parse nvidia-smi %q: %w", line, err)
	}

	return strings.TrimSpace(name), mib * bytesPerMiB, nil
}
