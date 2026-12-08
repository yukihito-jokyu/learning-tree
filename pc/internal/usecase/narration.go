package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// deckNarrator は、デッキのシーンごとのナレーションを声にして時間軸を作る。作成の AI の deck_voice と、
// 画面での手直しの反映（設計書の「動画の中身を手直しする」の4）で同じ手順を使う。logStep は、うまくいった命令の出力を
// 依頼のログに1行残す。
type deckNarrator struct {
	decks   MotionDeckClient
	tts     LocalTTSClient
	now     func() time.Time
	logStep func(name, output string)
}

// narration は、声を作ったシーンと、シーンの数と、ssml と timeline の命令の出力。
type narration struct {
	made     []string
	scenes   int
	ssml     string
	timeline string
}

// narrate は、deck の SSML を motion-deck の ssml で作り直し、motion.hash が今の値と違うか WAV の無いシーンだけを sel の声で
// local-tts の speak にかけて narration/scenes に置き、最後に timeline で時間軸を作る（docs/detailed/voice/common.md の判断
// 「デッキのナレーションは…」）。SSML の印が speak の記録に足りなければ、そのシーンを置かずに STEP_FAILED にする。
func (n deckNarrator) narrate(ctx context.Context, sel voice.Selection, deck string) (narration, error) {
	scenes, ssml, err := n.decks.SSMLDeck(ctx, deck)
	if ssml != "" {
		n.logStep("ssml", ssml)
	}

	if err != nil {
		return narration{}, fmt.Errorf("ssml: %w", err)
	}

	out := narration{scenes: len(scenes), ssml: ssml}

	for _, s := range scenes {
		made, sceneErr := n.scene(ctx, sel, deck, s)
		if sceneErr != nil {
			return narration{}, sceneErr
		}

		if made {
			out.made = append(out.made, s.Scene)
		}
	}

	out.timeline, err = n.decks.TimelineDeck(ctx, deck)
	if err != nil {
		return narration{}, fmt.Errorf("timeline: %w", err)
	}

	n.logStep("timeline", out.timeline)

	return out, nil
}

// scene は、1つのシーンの原稿の motion.hash が今の値と違えば声を作って置き、作ったかを返す。
func (n deckNarrator) scene(ctx context.Context, sel voice.Selection, deck string, s DeckSSML) (bool, error) {
	hash := voice.NarrationHash(s.SSML, sel)

	old, err := n.decks.NarrationHash(ctx, deck, s.Scene)
	if err != nil {
		return false, fmt.Errorf("read narration %s: %w", s.Scene, err)
	}

	if old == hash {
		return false, nil
	}

	motion := NarrationMotion{
		Hash: hash, TTS: voice.NarrationTTS, Voice: sel.Ref(), Engine: string(sel.Engine()), Created: n.now(),
	}

	err = n.tts.SpeakSSML(ctx, speechOf(sel, ""), s.SSML, func(res TTSSpeechResult) error {
		if missing := voice.MissingMarks(s.SSML, res.Marks); len(missing) > 0 {
			return &StepError{Output: fmt.Sprintf(
				"シーン %s の声に、SSML の印 %s の時刻が無い。", s.Scene, strings.Join(missing, "・"))}
		}

		return n.decks.PlaceNarration(ctx, deck, DeckNarration{
			Scene: s.Scene, WAV: res.WAV, Result: res.Result, Motion: motion,
		})
	})
	if err != nil {
		return false, fmt.Errorf("speak scene %s: %w", s.Scene, ttsError(err))
	}

	return true, nil
}
