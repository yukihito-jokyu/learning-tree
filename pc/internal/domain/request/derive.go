package request

import (
	"fmt"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// nearbyRangeMs は、{前後の字幕} に入れる文の始まりの、切り出し点からの前後の幅（設計書の「時刻の前後30秒に始まる文」）。
const nearbyRangeMs = 30 * msPerSecond

// msPerSecond と secondsPerMinute は、切り出し点を分:秒にするときの単位。
const (
	msPerSecond      = 1000
	secondsPerMinute = 60
)

// 送る文に付ける決まった文（設計書の「用語と時刻から派生の作成を頼む」の2と4）。
const (
	// originScenePrompt は、「どこから来たか」の場面を頼む文。元の動画の題・切り出し点の時刻・用語を順に入れる。
	originScenePrompt = "\n\n最初の場面に「どこから来たか」の場面を入れ、" +
		"元の動画「%s」の %s に出てきた「%s」から切り出した動画であることを示してください。"
	// deriveTitlePrompt は、作成の AI に派生の題を付けてもらう文。
	deriveTitlePrompt = "この動画の題を内容に合わせて付け、デッキの script.json の title に書いてください" +
		"（前後の空白を除いて1〜100文字）。\n"
)

// Cue は、動画の字幕の1文（motion-deck の timeline.js の scenes[].cues）。時刻は動画の始まりからのミリ秒。
type Cue struct {
	Text    string
	StartMs int64
	EndMs   int64
}

// DeriveCreate は、派生の作成の依頼を作るのに使う値。
type DeriveCreate struct {
	// Project は動画を入れるプロジェクト。
	Project *project.Project
	// Video は一緒に作る作成中の派生。切り出し元・切り出し点・用語を持つ。
	Video *video.Video
	// Parent は切り出し元の動画。
	Parent *video.Video
	// Template は選んだテンプレート。派生用の保存済みでなければならない。
	Template *template.Template
	// Cues は切り出し元の字幕の文。時刻の順に並ぶ。
	Cues []Cue
	// AddOriginScene は、最初に「どこから来たか」の場面を入れるか（設計書の app_settings.add_origin_scene）。
	AddOriginScene bool
	// Agent は依頼を作る作成の AI。ResolveAgent で決めたもの。
	Agent Agent
	// Model は作成の AI のモデル。ResolveModel で決めたもので、空は「指定しない」。
	Model string
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
	// Source は頼んだ端末。ゼロの値は PC の画面。
	Source Source
}

// CheckDeriveTemplate は、t が派生の作成に使える（派生用の保存済みの）テンプレートかを確かめる。使えなければ ErrInvalidTemplateID を返す。
func CheckDeriveTemplate(t *template.Template) error {
	if t.Kind() != template.KindDerive || t.State() != template.StateSaved {
		return ErrInvalidTemplateID
	}

	return nil
}

// NewDeriveCreate は、派生の作成の依頼を、待ちの状態で作る（設計書の「用語と時刻から派生の作成を頼む」の2〜3）。
// テンプレートが派生用の保存済みでなければ ErrInvalidTemplateID を返す。
// 指示文は、テンプレートの差し込む項目を値に置き換えて作り、「どこから来たか」の場面を入れるなら決まった文を足す。
// 時刻は分:秒の2けたずつ、字幕は切り出し点を含む文、前後の字幕は切り出し点の前後30秒に始まる文を、改行でつなぐ。
func NewDeriveCreate(in DeriveCreate, now time.Time) (*Request, error) {
	t := in.Template
	if err := CheckDeriveTemplate(t); err != nil {
		return nil, err
	}

	cut, _ := in.Video.Cut()
	at := formatCutTime(cut.TimeMs)

	instruction := t.FillDerive(template.DeriveValues{
		ParentTitle:     in.Parent.Title(),
		Time:            at,
		Term:            cut.Term,
		Subtitle:        joinCues(in.Cues, func(c Cue) bool { return c.StartMs <= cut.TimeMs && cut.TimeMs < c.EndMs }),
		NearbySubtitles: joinCues(in.Cues, func(c Cue) bool { return abs(c.StartMs-cut.TimeMs) <= nearbyRangeMs }),
		ProjectName:     in.Project.Name(),
		Voice:           in.Project.Voice(),
	})

	if in.AddOriginScene {
		instruction += fmt.Sprintf(originScenePrompt, in.Parent.Title(), at, cut.Term)
	}

	return &Request{
		id:            NewID(),
		projectID:     in.Project.ID(),
		videoID:       in.Video.ID(),
		kind:          KindDeriveCreate,
		origin:        in.Source.Origin(),
		source:        in.Source,
		templateID:    t.ID(),
		agent:         in.Agent,
		model:         in.Model,
		instruction:   instruction,
		state:         StateWaiting,
		queuePosition: in.QueuePosition,
		createdAt:     now,
	}, nil
}

// formatCutTime は、切り出し点のミリ秒を、分:秒の2けたずつ（例 05:10）にする。秒より細かい分は切り捨てる。
func formatCutTime(ms int64) string {
	seconds := ms / msPerSecond

	return fmt.Sprintf("%02d:%02d", seconds/secondsPerMinute, seconds%secondsPerMinute)
}

// joinCues は、keep に合う字幕の文を、並びの順に改行でつなぐ。
func joinCues(cues []Cue, keep func(Cue) bool) string {
	var lines []string

	for _, c := range cues {
		if keep(c) {
			lines = append(lines, c.Text)
		}
	}

	return strings.Join(lines, "\n")
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}

	return n
}
