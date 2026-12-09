package youtubeupload_test

import (
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const maxDescriptionBytes = 5000

func TestNewMetadata(t *testing.T) {
	t.Parallel()

	// 「あ」は UTF-8 で 3 バイト。5000 バイトを超える本文を、表記の行の前で文字の境で切ることを確かめる
	long := strings.Repeat("あ", 2000)

	tests := []struct {
		name            string
		videoTitle      string
		projectName     string
		pageURL         string
		characters      []string
		wantTitle       string
		wantDescription string
	}{
		{
			name:            "題の「<」と「>」を全角にし、公開していなければ説明文は名前だけ",
			videoTitle:      "chan<- と <-ch",
			projectName:     "Go の並行",
			wantTitle:       "chan＜- と ＜-ch",
			wantDescription: "Go の並行",
		},
		{
			name:            "公開していれば名前と改行と公開ページの住所",
			videoTitle:      "題",
			projectName:     "Go の並行",
			pageURL:         "https://example.com/p/go",
			wantTitle:       "題",
			wantDescription: "Go の並行\nhttps://example.com/p/go",
		},
		{
			name:            "VOICEVOX の話者なら最後に表記の行を足し、同じ表記は1回だけ",
			videoTitle:      "題",
			projectName:     "<名前>",
			characters:      []string{"ずんだもん", "もち子さん", "ずんだもん"},
			wantTitle:       "題",
			wantDescription: "＜名前＞\n\nVOICEVOX:ずんだもん\nVOICEVOX:もち子(cv 明日葉よもぎ)",
		},
		{
			name:        "5000 バイトを超えるなら表記の行を残して本文を文字の境で切る",
			videoTitle:  "題",
			projectName: long,
			characters:  []string{"ずんだもん"},
			wantTitle:   "題",
			wantDescription: strings.Repeat(
				"あ",
				(maxDescriptionBytes-len("\n\nVOICEVOX:ずんだもん"))/3,
			) + "\n\nVOICEVOX:ずんだもん",
		},
		{
			name:            "表記が無く 5000 バイトを超えるなら文字の境で切る",
			videoTitle:      "題",
			projectName:     long,
			wantTitle:       "題",
			wantDescription: strings.Repeat("あ", maxDescriptionBytes/3),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := youtubeupload.NewMetadata(tt.videoTitle, tt.projectName, tt.pageURL, tt.characters)

			if got.Title() != tt.wantTitle || got.Description() != tt.wantDescription {
				t.Fatalf(
					"NewMetadata() = %q %q, want %q %q",
					got.Title(),
					got.Description(),
					tt.wantTitle,
					tt.wantDescription,
				)
			}

			if len(got.Description()) > maxDescriptionBytes {
				t.Fatalf("説明文が %d バイトで上限を超えた", len(got.Description()))
			}
		})
	}
}
