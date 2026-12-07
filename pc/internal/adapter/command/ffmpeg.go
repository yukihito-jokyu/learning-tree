package command

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// ffmpegLookupBegin と ffmpegLookupEnd は、シェルの答えの FFmpeg の場所を囲む印。シェルの初期化が出す文字に混ざっても取り出せるようにする。
	ffmpegLookupBegin = "__LT_FFMPEG__"
	ffmpegLookupEnd   = "__LT_FFMPEG_END__"
	// ffmpegLookupCommand は、学習者のシェルで FFmpeg の場所を聞く命令。GUI から起動したアプリの PATH には
	// Homebrew などの場所が入っていないので、ターミナルと同じ PATH で探す。
	ffmpegLookupCommand = `printf '\n` + ffmpegLookupBegin + `%s` + ffmpegLookupEnd + `\n' "$(command -v ffmpeg)"`
	// ffmpegLookupTimeout は、シェルの答えを待つ上限。
	ffmpegLookupTimeout = 15 * time.Second
	// ffmpegTimeout は、FFmpeg の長さの測りと変換を合わせて待つ上限（設計書の「録音を確かめる（VoiceService.CheckRecording）」の60秒）。
	ffmpegTimeout = 60 * time.Second
	// ffmpegWaitDelay は、命令を止めた後に、標準入出力が閉じるのを待つ上限。
	ffmpegWaitDelay = 3 * time.Second
	// maxFFmpegOutput は、FFmpeg の標準エラーを読む上限。理由はログにだけ残すので、末尾が分かれば足りる。
	maxFFmpegOutput = 64 << 10

	// recordingSampleRate は、WAV にするときの標本化の周波数（24kHz）。recordingBytesPerSecond は、モノラルの16ビットでの1秒の大きさ。
	recordingSampleRate     = 24000
	recordingBytesPerSecond = recordingSampleRate * 2

	// recordingInput と recordingOutput は、一時のフォルダに置く録音と WAV の名前（録音には拡張子を付ける）。
	recordingInput  = "input"
	recordingOutput = "output.wav"

	// recordingDirPerm と recordingFilePerm は、一時のフォルダとその中のファイルの権限。学習者だけが読み書きする。
	recordingDirPerm  = 0o750
	recordingFilePerm = 0o600
)

var _ usecase.RecordingConverter = (*FFmpegClient)(nil)

var errNoWAVData = errors.New("command: no data chunk in wav")

// FFmpegClient は、学習者が入れた FFmpeg で、声を作るために受けた録音を WAV にする。
type FFmpegClient struct {
	shell   string
	environ []string
	workDir string
}

// NewFFmpegClient は FFmpegClient を作る。shell は FFmpeg を探す学習者のログインシェル、environ は命令に渡す環境変数、
// tmpDir はアプリのデータのフォルダの tmp。録音ごとの一時のフォルダは、その中の tts に作る（設計書の「録音を確かめる」）。
func NewFFmpegClient(shell string, environ []string, tmpDir string) *FFmpegClient {
	return &FFmpegClient{shell: shell, environ: environ, workDir: filepath.Join(tmpDir, "tts")}
}

// Measure は、録音を一時のフォルダに書き、FFmpeg で 24kHz・モノラル・16ビットの WAV にして、data の大きさから求めた長さ（秒）と
// WAV のバイト列を返す（設計書の「録音を確かめる（VoiceService.CheckRecording）」と、声の登録で voice add に渡す WAV）。
// 一時のフォルダは返す前に消す。
// 小さくても長い録音で一時のフォルダが膨らまないよう、先に同じ形の PCM を標準出力へ流して数え（ディスクに書かない）、
// maxSeconds を超えるときは WAV を作らずにその長さを返す。範囲の中のときだけ、maxSeconds で切って WAV にする。
// 2回の FFmpeg は、合わせて ffmpegTimeout で打ち切る。
func (c *FFmpegClient) Measure(
	ctx context.Context,
	data []byte,
	ext string,
	maxSeconds float64,
) (*usecase.MeasuredRecording, error) {
	ffmpeg, err := c.lookupFFmpeg(ctx)
	if err != nil {
		return nil, err
	}

	if err = os.MkdirAll(c.workDir, recordingDirPerm); err != nil {
		return nil, fmt.Errorf("make recording work dir: %w", err)
	}

	dir, err := os.MkdirTemp(c.workDir, "recording-")
	if err != nil {
		return nil, fmt.Errorf("make recording dir: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	input := recordingInput + "." + ext
	if err = os.WriteFile(filepath.Join(dir, input), data, recordingFilePerm); err != nil {
		return nil, fmt.Errorf("write recording: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, ffmpegTimeout)
	defer cancel()

	// 1回目：WAV の data と同じ PCM を標準出力へ流し、大きさだけを数える
	pcm := &byteCounter{}
	if err = c.runFFmpeg(ctx, ffmpeg, dir, recordingArgs(input, "-f", "s16le", "-"), pcm); err != nil {
		return nil, err
	}

	if seconds := float64(pcm.n) / recordingBytesPerSecond; seconds > maxSeconds {
		return &usecase.MeasuredRecording{Seconds: seconds}, nil
	}

	// 2回目：maxSeconds で切って WAV にする。-bitexact で、同じ録音なら同じ WAV にする
	limit := strconv.FormatFloat(maxSeconds, 'f', -1, 64)
	wavArgs := recordingArgs(input, "-t", limit, "-bitexact", "-f", "wav", "-y", recordingOutput)

	if err = c.runFFmpeg(ctx, ffmpeg, dir, wavArgs, io.Discard); err != nil {
		return nil, err
	}

	wavPath := filepath.Join(dir, recordingOutput)

	size, err := wavDataSize(wavPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", usecase.ErrRecordingUnreadable, err)
	}

	// maxSeconds で切った WAV なので、大きさは maxSeconds 分の PCM と見出しの分に収まる
	wav, err := os.ReadFile(wavPath)
	if err != nil {
		return nil, fmt.Errorf("read recording wav: %w", err)
	}

	return &usecase.MeasuredRecording{Seconds: float64(size) / recordingBytesPerSecond, WAV: wav}, nil
}

// recordingArgs は、録音を 24kHz・モノラル・16ビットの PCM にする FFmpeg の引数に、出力の形の引数 out を足す。
// -map_metadata -1 で、出力に書く情報を減らす。
func recordingArgs(input string, out ...string) []string {
	args := []string{
		"-nostdin",
		"-hide_banner",
		"-loglevel",
		"error",
		"-i",
		input,
		"-vn",
		"-map_metadata",
		"-1",
		"-ac",
		"1",
		"-ar",
		strconv.Itoa(recordingSampleRate),
		"-c:a",
		"pcm_s16le",
	}

	return append(args, out...)
}

// runFFmpeg は、dir で FFmpeg を動かし、標準出力を stdout へ渡す。失敗したら、標準エラーの最後の行を付けて
// ErrRecordingUnreadable を包んで返す。
func (c *FFmpegClient) runFFmpeg(ctx context.Context, ffmpeg, dir string, args []string, stdout io.Writer) error {
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	cmd.Dir = dir
	cmd.Env = c.environ
	cmd.WaitDelay = ffmpegWaitDelay
	stopWithChildren(cmd)

	out := &cappedTail{limit: maxFFmpegOutput}
	cmd.Stdout = stdout
	cmd.Stderr = out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: ffmpeg: %w: %s", usecase.ErrRecordingUnreadable, err, lastFFmpegLine(out.Bytes()))
	}

	return nil
}

// byteCounter は、書かれたバイトの数だけを数え、中身は捨てる。
type byteCounter struct {
	n int64
}

func (b *byteCounter) Write(p []byte) (int, error) {
	b.n += int64(len(p))

	return len(p), nil
}

// lookupFFmpeg は、学習者のシェルを対話のログインシェル（-ilc）で起こし、FFmpeg の場所を聞く。
// シェルが答えないときは、local-tts の uv を探すときと同じく ErrShellNoAnswer を包んで返す。
func (c *FFmpegClient) lookupFFmpeg(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, ffmpegLookupTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.shell, "-ilc", ffmpegLookupCommand) //nolint:gosec // G204: 学習者のシェルに決まった命令を聞く
	cmd.Env = c.environ
	cmd.WaitDelay = ffmpegWaitDelay
	stopWithChildren(cmd)

	// 初期化が後ろに残したものが出力を閉じないときは、答えを出した後でも err が入る。答えが読めれば使う
	out, runErr := cmd.Output()

	_, rest, ok := strings.Cut(string(out), ffmpegLookupBegin)
	if ok {
		rest, _, ok = strings.Cut(rest, ffmpegLookupEnd)
	}

	if !ok {
		return "", fmt.Errorf("%w: %s -ilc: %w", usecase.ErrShellNoAnswer, c.shell, runErr)
	}

	if rest == "" {
		return "", usecase.ErrFFmpegMissing
	}

	return rest, nil
}

// wavDataSize は、WAV のチャンクを順にたどり、data の大きさを返す。中身は読まない。
func wavDataSize(path string) (uint32, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open wav: %w", err)
	}

	defer func() { _ = f.Close() }()

	var riff [12]byte
	if _, err = io.ReadFull(f, riff[:]); err != nil || string(riff[0:4]) != "RIFF" || string(riff[8:12]) != "WAVE" {
		return 0, fmt.Errorf("read wav header: %w", errors.Join(errNoWAVData, err))
	}

	for {
		var chunk [8]byte
		if _, err = io.ReadFull(f, chunk[:]); err != nil {
			return 0, fmt.Errorf("read wav chunk: %w", errors.Join(errNoWAVData, err))
		}

		size := binary.LittleEndian.Uint32(chunk[4:8])
		if string(chunk[0:4]) == "data" {
			return size, nil
		}

		// チャンクの大きさが奇数なら、後ろに1バイトの埋めがある
		if _, err = f.Seek(int64(size)+int64(size&1), io.SeekCurrent); err != nil {
			return 0, fmt.Errorf("skip wav chunk: %w", err)
		}
	}
}

// lastFFmpegLine は、FFmpeg の標準エラーの最後の行を返す。
func lastFFmpegLine(out []byte) string {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))

	return string(lines[len(lines)-1])
}

// cappedTail は、書かれたものの末尾を limit バイトまで残す。FFmpeg が長く出し続けても、メモリを使いすぎない。
type cappedTail struct {
	limit int
	buf   []byte
}

func (b *cappedTail) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	if over := len(b.buf) - b.limit; over > 0 {
		b.buf = b.buf[over:]
	}

	return len(p), nil
}

// Bytes は残した末尾を返す。
func (b *cappedTail) Bytes() []byte { return b.buf }
