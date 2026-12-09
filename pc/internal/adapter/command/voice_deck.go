package command

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// デッキのナレーションの置き場所（docs/detailed/voice/common.md の判断「デッキのナレーションは…」の motion-deck の決まり）。
// os.Root の中のパスなので / で区切る。
const (
	// ssmlDir は、motion-deck の ssml がシーンごとの SSML を書くフォルダ。
	ssmlDir = "build/ssml"
	// narrationDir は、シーンごとの声（<シーンのID>.wav）と印（<シーンのID>.json）を置くフォルダ。
	narrationDir = "narration/scenes"
	// ssmlExt・wavExt・jsonExt は、SSML・声・印のファイルの終わり。
	ssmlExt = ".ssml"
	wavExt  = ".wav"
	jsonExt = ".json"
	// maxDeckFile は、読む SSML と印の .json の大きさの上限。1シーンの文の数が多くても収まる。
	maxDeckFile = 1 << 20
	// deckDirPerm と deckFilePerm は、デッキの中に作るフォルダとファイルの権限。
	deckDirPerm  = 0o750
	deckFilePerm = 0o600
)

var errDeckFileTooLarge = errors.New("command: deck file too large")

// narrationMotion は、印の .json に足す motion の欄。名前は motion-deck の .json のまま。
type narrationMotion struct {
	Hash    string `json:"hash"`
	TTS     string `json:"tts"`
	Voice   string `json:"voice"`
	Engine  string `json:"engine"`
	Created string `json:"created"`
}

// narrationMarks は、印の .json のうち、作り直しの判定に読む motion の欄。
type narrationMarks struct {
	Motion narrationHash `json:"motion"`
}

// narrationHash は、motion の欄の hash と voice。
type narrationHash struct {
	Hash  string `json:"hash"`
	Voice string `json:"voice"`
}

// SSMLDeck は、deck の build/ssml を消してから motion-deck の ssml を動かし、できた .ssml をシーンの ID（ファイルの名前）の
// 順に、ssml の出力の末尾と一緒に返す。ssml がうまくいった後に読めないときも、出力を誤りと一緒に返す。消すのと読むのはデッキを根にした os.Root の中で行い、デッキの外を指すリンクはたどらない。
func (c *Client) SSMLDeck(ctx context.Context, deck string) ([]usecase.DeckSSML, string, error) {
	root, err := os.OpenRoot(deck)
	if err != nil {
		return nil, "", &usecase.StepError{Output: "デッキのフォルダを開けない: " + err.Error()}
	}
	defer root.Close()

	if err = root.RemoveAll(ssmlDir); err != nil {
		return nil, "", &usecase.StepError{Output: "前の SSML を消せない: " + err.Error()}
	}

	output, err := c.motion(ctx, "ssml", deck)
	if err != nil {
		return nil, "", err
	}

	entries, err := fs.ReadDir(root.FS(), ssmlDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, output, nil
	}

	if err != nil {
		return nil, output, &usecase.StepError{Output: "SSML のフォルダを読めない: " + err.Error()}
	}

	var out []usecase.DeckSSML

	for _, e := range entries {
		scene := strings.TrimSuffix(e.Name(), ssmlExt)
		if !e.Type().IsRegular() || scene == e.Name() || scene == "" {
			continue
		}

		data, readErr := readRootFile(root, path.Join(ssmlDir, e.Name()))
		if readErr != nil {
			return nil, output, &usecase.StepError{Output: "SSML を読めない: " + readErr.Error()}
		}

		out = append(out, usecase.DeckSSML{Scene: scene, SSML: string(data)})
	}

	return out, output, nil
}

// NarrationHash は、deck の narration/scenes/<scene>.json の motion.hash を返す。.json か同じ名前の .wav が無いか、
// .json を JSON として読めなければ空を返す（作り直す）。
func (*Client) NarrationHash(_ context.Context, deck, scene string) (string, error) {
	root, err := os.OpenRoot(deck)
	if err != nil {
		return "", fmt.Errorf("open deck: %w", err)
	}
	defer root.Close()

	marks, err := readNarrationMarks(root, scene)

	return marks.Hash, err
}

// NarrationVoices は、deck の timeline.js のシーンの順に、各シーンの印の motion.voice を返す。.json か同じ名前の .wav が
// 無いか、.json を JSON として読めないシーンは空にする。timeline.js に無いシーンの印（消したシーンの残り）は読まない。
func (*Client) NarrationVoices(_ context.Context, deck string) ([]string, error) {
	tl, err := readTimeline(filepath.Join(deck, "timeline.js"))
	if err != nil {
		return nil, fmt.Errorf("read timeline: %w", err)
	}

	root, err := os.OpenRoot(deck)
	if err != nil {
		return nil, fmt.Errorf("open deck: %w", err)
	}
	defer root.Close()

	voices := make([]string, 0, len(tl.Scenes))

	for _, sc := range tl.Scenes {
		marks, readErr := readNarrationMarks(root, sc.ID)
		if readErr != nil {
			return nil, readErr
		}

		voices = append(voices, marks.Voice)
	}

	return voices, nil
}

// PlaceNarration は、n の WAV を deck の narration/scenes/<シーンのID>.wav に写し、最後に speak の時刻の JSON に motion の欄を
// 足した .json を書く（.json が今の hash になるのは WAV がそろった後だけ）。どちらも同じフォルダの一時のファイルに書いてから
// 名前を変えるので、途中で止まっても書きかけを残さない。書くのはデッキを根にした os.Root の中だけ。
func (*Client) PlaceNarration(_ context.Context, deck string, n usecase.DeckNarration) error {
	marks, err := withMotion(n.Result, narrationMotion{
		Hash: n.Motion.Hash, TTS: n.Motion.TTS, Voice: n.Motion.Voice, Engine: n.Motion.Engine,
		Created: n.Motion.Created.Format(time.RFC3339),
	})
	if err != nil {
		return err
	}

	root, err := os.OpenRoot(deck)
	if err != nil {
		return fmt.Errorf("open deck: %w", err)
	}
	defer root.Close()

	if err = root.MkdirAll(narrationDir, deckDirPerm); err != nil {
		return fmt.Errorf("make narration dir: %w", err)
	}

	wav, err := os.Open(n.WAV)
	if err != nil {
		return fmt.Errorf("open speak wav: %w", err)
	}
	defer wav.Close()

	if err = placeInRoot(root, path.Join(narrationDir, n.Scene+wavExt), wav); err != nil {
		return fmt.Errorf("place wav: %w", err)
	}

	if err = placeInRoot(root, path.Join(narrationDir, n.Scene+jsonExt), bytes.NewReader(marks)); err != nil {
		return fmt.Errorf("place marks: %w", err)
	}

	return nil
}

// TimelineDeck は、motion-deck の timeline で時間軸を作り、出力の末尾を返す。
func (c *Client) TimelineDeck(ctx context.Context, deck string) (string, error) {
	return c.motion(ctx, "timeline", deck)
}

// withMotion は、speak の時刻の JSON に motion の欄を足した JSON を返す。ほかの欄は値を書き換えずに残す。
// SSML の文から来た <・>・& を \u003c などに書き換えない。
func withMotion(result []byte, motion narrationMotion) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(result, &fields); err != nil {
		return nil, fmt.Errorf("parse speak result: %w", err)
	}

	var m bytes.Buffer

	enc := json.NewEncoder(&m)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(motion); err != nil {
		return nil, fmt.Errorf("marshal motion: %w", err)
	}

	fields["motion"] = bytes.TrimSpace(m.Bytes())

	var out bytes.Buffer

	enc = json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	if err := enc.Encode(fields); err != nil {
		return nil, fmt.Errorf("marshal marks: %w", err)
	}

	return out.Bytes(), nil
}

// placeInRoot は、src を root の中の name と同じフォルダの一時のファイルに書き、閉じてから name に名前を変える。
// 失敗したら一時のファイルを消す。
func placeInRoot(root *os.Root, name string, src io.Reader) error {
	tmp := path.Join(path.Dir(name), ".deck_voice-"+rand.Text()+path.Ext(name))

	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, deckFilePerm)
	if err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}

	_, err = io.Copy(f, src)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}

	if err == nil {
		err = root.Rename(tmp, name)
	}

	if err != nil {
		return errors.Join(fmt.Errorf("place %s: %w", name, err), root.Remove(tmp))
	}

	return nil
}

// readRootFile は、root の中の name を、上限を超えないことを確かめてから読む。
func readRootFile(root *os.Root, name string) ([]byte, error) {
	info, err := root.Stat(name)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", name, err)
	}

	if info.Size() > maxDeckFile {
		return nil, fmt.Errorf("%w: %s %d bytes", errDeckFileTooLarge, name, info.Size())
	}

	data, err := root.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	return data, nil
}

// readNarrationMarks は、root の narration/scenes/<scene>.json の motion の欄を返す。.json か同じ名前の .wav が無いか、
// .json を JSON として読めなければ空の欄を返す。
func readNarrationMarks(root *os.Root, scene string) (narrationHash, error) {
	if !regularInRoot(root, path.Join(narrationDir, scene+wavExt)) {
		return narrationHash{}, nil
	}

	data, err := readRootFile(root, path.Join(narrationDir, scene+jsonExt))
	if errors.Is(err, fs.ErrNotExist) {
		return narrationHash{}, nil
	}

	if err != nil {
		return narrationHash{}, fmt.Errorf("read narration: %w", err)
	}

	return parseNarrationMarks(data), nil
}

// regularInRoot は、root の name が普通のファイル（リンクでない）かを返す。
func regularInRoot(root *os.Root, name string) bool {
	info, err := root.Lstat(name)

	return err == nil && info.Mode().IsRegular()
}

// parseNarrationMarks は、印の .json の motion の欄を返す。JSON として読めなければ空の欄を返す。
func parseNarrationMarks(data []byte) narrationHash {
	var marks narrationMarks
	if json.Unmarshal(data, &marks) != nil {
		return narrationHash{}
	}

	return marks.Motion
}
