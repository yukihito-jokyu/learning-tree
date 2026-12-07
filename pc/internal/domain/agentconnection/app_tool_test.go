package agentconnection_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestNewAppToolCall(t *testing.T) {
	t.Parallel()

	type want struct {
		section agentconnection.GuideSection
		deck    string
		title   string
		scenes  []string
		page    int
		ssml    string
		text    string
		out     string
	}

	tests := []struct {
		name    string
		tool    string
		args    agentconnection.AppToolArguments
		want    want
		wantErr error
	}{
		{
			name: "guide は節を受ける", tool: "guide",
			args: agentconnection.AppToolArguments{Section: new("narration")},
			want: want{section: agentconnection.GuideNarration},
		},
		{
			name: "guide の知らない節は断る", tool: "guide",
			args: agentconnection.AppToolArguments{Section: new("player")}, wantErr: agentconnection.ErrInvalidSection,
		},
		{name: "guide に節が無ければ断る", tool: "guide", wantErr: agentconnection.ErrInvalidSection},
		{
			name: "deck_init は空のデッキ（出力先そのもの）と題を受け、題の前後の空白を除く", tool: "deck_init",
			args: agentconnection.AppToolArguments{Deck: new(""), Title: new("  sync の使い方 ")},
			want: want{title: "sync の使い方"},
		},
		{
			name: "題は100文字まで", tool: "deck_init",
			args: agentconnection.AppToolArguments{Deck: new(""), Title: new(strings.Repeat("あ", 100))},
			want: want{title: strings.Repeat("あ", 100)},
		},
		{
			name: "題が101文字なら断る", tool: "deck_init",
			args:    agentconnection.AppToolArguments{Deck: new(""), Title: new(strings.Repeat("あ", 101))},
			wantErr: agentconnection.ErrInvalidTitle,
		},
		{
			name: "- で始まる題は命令の選択肢になるので断る", tool: "deck_init",
			args:    agentconnection.AppToolArguments{Deck: new(""), Title: new("--template x")},
			wantErr: agentconnection.ErrInvalidTitle,
		},
		{
			name: "改行を含む題は断る", tool: "deck_init",
			args:    agentconnection.AppToolArguments{Deck: new(""), Title: new("a\nb")},
			wantErr: agentconnection.ErrInvalidTitle,
		},
		{
			name: "deck_init に題が無ければ断る", tool: "deck_init",
			args: agentconnection.AppToolArguments{Deck: new("")}, wantErr: agentconnection.ErrInvalidTitle,
		},
		{
			name: "deck_check にデッキが無ければ断る", tool: "deck_check",
			args: agentconnection.AppToolArguments{Title: new("x")}, wantErr: agentconnection.ErrInvalidDeck,
		},
		{
			name: "deck_voice はデッキを受け、ほかの引数は無視する", tool: "deck_voice",
			args: agentconnection.AppToolArguments{Deck: new("sub"), Text: new("x")},
			want: want{deck: "sub"},
		},
		{
			name: "deck_voice にデッキが無ければ断る", tool: "deck_voice", wantErr: agentconnection.ErrInvalidDeck,
		},
		{
			name: "デッキは1000文字まで", tool: "deck_check",
			args: agentconnection.AppToolArguments{Deck: new(strings.Repeat("a", 1000))},
			want: want{deck: strings.Repeat("a", 1000)},
		},
		{
			name: "デッキが1001文字なら断る", tool: "deck_check",
			args:    agentconnection.AppToolArguments{Deck: new(strings.Repeat("a", 1001))},
			wantErr: agentconnection.ErrInvalidDeck,
		},
		{
			name: "deck_still は既定で1回目のすべてのシーン", tool: "deck_still",
			args: agentconnection.AppToolArguments{Deck: new("deck")}, want: want{deck: "deck", page: 1},
		},
		{
			name: "deck_still はシーンをカンマで分け、page を受ける",
			tool: "deck_still",
			args: agentconnection.AppToolArguments{
				Deck:   new(""),
				Scenes: new("intro, sync-wg"),
				Page:   new(int64(1000)),
			},
			want: want{scenes: []string{"intro", "sync-wg"}, page: 1000},
		},
		{
			name: "page が0なら断る",
			tool: "deck_still",
			args: agentconnection.AppToolArguments{
				Deck: new(""),
				Page: new(int64(0)),
			},
			wantErr: agentconnection.ErrInvalidPage,
		},
		{
			name: "page が1001なら断る", tool: "deck_still",
			args:    agentconnection.AppToolArguments{Deck: new(""), Page: new(int64(1001))},
			wantErr: agentconnection.ErrInvalidPage,
		},
		{
			name: "- で始まるシーンの ID は断る", tool: "deck_still",
			args:    agentconnection.AppToolArguments{Deck: new(""), Scenes: new("intro,--live")},
			wantErr: agentconnection.ErrInvalidScenes,
		},
		{
			name: "空のシーンの ID は断る",
			tool: "deck_still",
			args: agentconnection.AppToolArguments{
				Deck:   new(""),
				Scenes: new("a,,b"),
			},
			wantErr: agentconnection.ErrInvalidScenes,
		},
		{
			name: "シーンは200個まで", tool: "deck_still",
			args: agentconnection.AppToolArguments{Deck: new(""), Scenes: new(strings.Repeat("s,", 199) + "s")},
			want: want{scenes: slices.Repeat([]string{"s"}, 200), page: 1},
		},
		{
			name: "シーンが201個なら断る", tool: "deck_still",
			args:    agentconnection.AppToolArguments{Deck: new(""), Scenes: new(strings.Repeat("s,", 200) + "s")},
			wantErr: agentconnection.ErrInvalidScenes,
		},
		{
			name: "voice_list は引数が無く、受けたキーは無視する", tool: "voice_list",
			args: agentconnection.AppToolArguments{Deck: new("../x"), Page: new(int64(0))},
		},
		{
			name: "voice_plan は SSML をそのまま受け、ほかのキーは無視する", tool: "voice_plan",
			args: agentconnection.AppToolArguments{SSML: new(" <speak>a</speak> "), Deck: new("../x")},
			want: want{ssml: " <speak>a</speak> "},
		},
		{
			name: "SSML は64KiBまで", tool: "voice_plan",
			args: agentconnection.AppToolArguments{SSML: new(strings.Repeat("a", 64<<10))},
			want: want{ssml: strings.Repeat("a", 64<<10)},
		},
		{
			name: "SSML が64KiBを1バイト超えたら断る", tool: "voice_plan",
			args:    agentconnection.AppToolArguments{SSML: new(strings.Repeat("a", 64<<10+1))},
			wantErr: agentconnection.ErrInvalidSSML,
		},
		{
			name: "SSML が空なら断る", tool: "voice_plan",
			args: agentconnection.AppToolArguments{SSML: new("")}, wantErr: agentconnection.ErrInvalidSSML,
		},
		{name: "SSML が無ければ断る", tool: "voice_plan", wantErr: agentconnection.ErrInvalidSSML},
		{
			name: "voice_speak は文と .wav の相対パスを受け、ほかのキーは無視する", tool: "voice_speak",
			args: agentconnection.AppToolArguments{Text: new("Q&A <入門>"), Out: new("voice/try.wav"), SSML: new("")},
			want: want{text: "Q&A <入門>", out: "voice/try.wav"},
		},
		{
			name: "文は300文字まで", tool: "voice_speak",
			args: agentconnection.AppToolArguments{Text: new(strings.Repeat("あ", 300)), Out: new("a.wav")},
			want: want{text: strings.Repeat("あ", 300), out: "a.wav"},
		},
		{
			name: "文が301文字なら断る", tool: "voice_speak",
			args:    agentconnection.AppToolArguments{Text: new(strings.Repeat("あ", 301)), Out: new("a.wav")},
			wantErr: agentconnection.ErrInvalidText,
		},
		{
			name: "空白だけの文は空として断る", tool: "voice_speak",
			args:    agentconnection.AppToolArguments{Text: new(" \n"), Out: new("a.wav")},
			wantErr: agentconnection.ErrInvalidText,
		},
		{
			name: "文が無ければ断る", tool: "voice_speak",
			args: agentconnection.AppToolArguments{Out: new("a.wav")}, wantErr: agentconnection.ErrInvalidText,
		},
		{
			name: ".wav で終わらない out は断る", tool: "voice_speak",
			args:    agentconnection.AppToolArguments{Text: new("あ"), Out: new("a.mp3")},
			wantErr: agentconnection.ErrInvalidOut,
		},
		{
			name: "名前が .wav だけの out は断る", tool: "voice_speak",
			args:    agentconnection.AppToolArguments{Text: new("あ"), Out: new("voice/.wav")},
			wantErr: agentconnection.ErrInvalidOut,
		},
		{
			name: "out は1000文字まで", tool: "voice_speak",
			args: agentconnection.AppToolArguments{Text: new("あ"), Out: new(strings.Repeat("a", 996) + ".wav")},
			want: want{text: "あ", out: strings.Repeat("a", 996) + ".wav"},
		},
		{
			name: "out が1001文字なら断る", tool: "voice_speak",
			args:    agentconnection.AppToolArguments{Text: new("あ"), Out: new(strings.Repeat("a", 997) + ".wav")},
			wantErr: agentconnection.ErrInvalidOut,
		},
		{
			name: "外を指す out も形が合えば受け、出力先の中かは次の段で確かめる", tool: "voice_speak",
			args: agentconnection.AppToolArguments{Text: new("あ"), Out: new("../a.wav")},
			want: want{text: "あ", out: "../a.wav"},
		},
		{
			name: "out が無ければ断る", tool: "voice_speak",
			args: agentconnection.AppToolArguments{Text: new("あ")}, wantErr: agentconnection.ErrInvalidOut,
		},
		{name: "知らない道具は断る", tool: "deck_run", wantErr: agentconnection.ErrInvalidTool},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := agentconnection.NewAppToolCall(tt.tool, tt.args)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewAppToolCall() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			same := string(got.Tool()) == tt.tool && got.Section() == tt.want.section && got.Deck() == tt.want.deck &&
				got.Title() == tt.want.title && slices.Equal(got.Scenes(), tt.want.scenes) &&
				got.Page() == tt.want.page && got.SSML() == tt.want.ssml && got.Text() == tt.want.text &&
				got.Out() == tt.want.out
			if !same {
				t.Errorf("NewAppToolCall() = %s %q %q %q %v %d %q %q, want %+v",
					got.Tool(), got.Section(), got.Deck(), got.Title(), got.Scenes(), got.Page(), got.Text(), got.Out(),
					tt.want)
			}
		})
	}
}
