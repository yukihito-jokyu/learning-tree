package voice_test

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestCredit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		character         string
		want              string
		wantNonCommercial bool
	}{
		{name: "表に無いキャラクターは VOICEVOX:名前", character: "ずんだもん", want: "VOICEVOX:ずんだもん"},
		{name: "もち子さんは表の表記", character: "もち子さん", want: "VOICEVOX:もち子(cv 明日葉よもぎ)"},
		{name: "Voidoll は表の表記", character: "Voidoll", want: "VOICEVOX:Voidoll(CV:丹下桜)"},
		{
			name:              "ユーレイちゃんは表の表記で、非営利だけで使える",
			character:         "ユーレイちゃん",
			want:              "VOICEVOX:ユーレイちゃん(CV:神崎零)",
			wantNonCommercial: true,
		},
		{name: "里石ユカは表の表記", character: "里石ユカ", want: "VOICEVOX:里石ユカ（つぼみ）"},
		{name: "No.7 は VOICEVOX:名前 で、非営利だけで使える", character: "No.7", want: "VOICEVOX:No.7", wantNonCommercial: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, gotNonCommercial := voice.Credit(tt.character), voice.NonCommercialOnly(tt.character)
			if got != tt.want || gotNonCommercial != tt.wantNonCommercial {
				t.Errorf("Credit() = (%q, %v), want (%q, %v)", got, gotNonCommercial, tt.want, tt.wantNonCommercial)
			}
		})
	}
}

func TestDescriptionWithCredits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		description string
		characters  []string
		want        string
	}{
		{
			name:        "説明の最後に、空行を挟んで表記を足す",
			description: "二分探索の考え方を説明します。\n",
			characters:  []string{"ずんだもん"},
			want:        "二分探索の考え方を説明します。\n\nVOICEVOX:ずんだもん",
		},
		{
			name:        "使った順に1行ずつ足し、同じ表記は1回だけにする",
			description: "説明",
			characters:  []string{"ずんだもん", "もち子さん", "ずんだもん"},
			want:        "説明\n\nVOICEVOX:ずんだもん\nVOICEVOX:もち子(cv 明日葉よもぎ)",
		},
		{
			name:        "説明に同じ行が既にあれば足さない",
			description: "説明\n\nVOICEVOX:ずんだもん",
			characters:  []string{"ずんだもん", "No.7"},
			want:        "説明\n\nVOICEVOX:ずんだもん\n\nVOICEVOX:No.7",
		},
		{
			name:        "全部の表記が既にあれば説明をそのまま返す",
			description: "説明\n\nVOICEVOX:ずんだもん\n",
			characters:  []string{"ずんだもん"},
			want:        "説明\n\nVOICEVOX:ずんだもん\n",
		},
		{name: "説明が空なら表記だけにする", description: "", characters: []string{"ずんだもん"}, want: "VOICEVOX:ずんだもん"},
		{name: "使った話者が無ければ説明をそのまま返す", description: "説明", want: "説明"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := voice.DescriptionWithCredits(tt.description, tt.characters); got != tt.want {
				t.Errorf("DescriptionWithCredits() = %q, want %q", got, tt.want)
			}
		})
	}
}
