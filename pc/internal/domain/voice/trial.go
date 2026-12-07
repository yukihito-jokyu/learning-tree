package voice

import (
	"strings"
	"unicode/utf8"
)

// maxTrialText は、試しに読む文の上限の文字数（設計書の「試しに読む（VoiceService.Try）」）。
const maxTrialText = 200

// Trial は、声の画面で試しに読む文と、読ませる声の選び方。
type Trial struct {
	text      string
	selection Selection
}

// NewTrial は、文・エンジン・声の名前・話者の ID・VOICEVOX ENGINE の場所を、この順に検証して試しに読むものを作る
// （設計書の「試しに読む」の検査順は text、selection）。文は空白だけでなく1〜200文字にする。
func NewTrial(text, engine, name string, speaker int64, voicevoxURL string) (Trial, error) {
	if strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > maxTrialText {
		return Trial{}, ErrInvalidText
	}

	sel, err := NewSelection(engine, name, speaker, voicevoxURL)
	if err != nil {
		return Trial{}, err
	}

	return Trial{text: text, selection: sel}, nil
}

// Text は試しに読む文を返す。
func (t Trial) Text() string { return t.text }

// Selection は読ませる声の選び方を返す。
func (t Trial) Selection() Selection { return t.selection }
