package appsetting_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

// spoofedURL は、設計書の「使うエンジンと既定の声を保存する」にある、前方一致をごまかす場所の例。
const spoofedURL = "http://127.0.0.1:1@example.com/" //nolint:gosec // G101: 利用者の名前の形をした試しの値で、資格情報ではない

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		key     string
		value   string
		wantErr error
	}{
		{name: "projects_root に絶対パスを渡すと作れる", key: "projects_root", value: absPath(10)},
		{
			// flow:#13/E10
			name:    "projects_root に相対パスを渡すと ErrInvalidValue",
			key:     "projects_root",
			value:   "projects",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "projects_root が空だと ErrInvalidValue",
			key:     "projects_root",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			// flow:#13/E14
			name:  "値がちょうど1000文字の絶対パスなら作れる",
			key:   "projects_root",
			value: absPath(1000),
		},
		{
			// flow:#13/E15
			name:    "値が1001文字なら ErrInvalidValue",
			key:     "projects_root",
			value:   absPath(1001),
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "theme に system を渡すと作れる", key: "theme", value: "system"},
		{name: "theme に light を渡すと作れる", key: "theme", value: "light"},
		{name: "theme に dark を渡すと作れる", key: "theme", value: "dark"},
		{
			name:    "theme に決まった値にない auto を渡すと ErrInvalidValue",
			key:     "theme",
			value:   "auto",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "theme が大文字の Dark だと ErrInvalidValue",
			key:     "theme",
			value:   "Dark",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "theme が空だと ErrInvalidValue",
			key:     "theme",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "default_voice に声の参照を渡すと作れる", key: "default_voice", value: "omnivoice:my-voice"},
		{name: "default_voice にモデルの声の参照を渡すと作れる", key: "default_voice", value: "voxcpm2:"},
		{
			name:    "default_voice に知らないエンジンの参照を渡すと ErrInvalidValue",
			key:     "default_voice",
			value:   "s2:my-voice",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "default_voice に負の話者を渡すと ErrInvalidValue",
			key:     "default_voice",
			value:   "voicevox:-1",
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "voicevox_url に自分の PC の場所を渡すと作れる", key: "voicevox_url", value: "http://localhost:50021"},
		{
			name:    "voicevox_url に外の住所を渡すと ErrInvalidValue",
			key:     "voicevox_url",
			value:   spoofedURL,
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			// flow:#13/E16
			name:    "名前が relay_url（設計書にはあるが、まだ受けない名前）なら ErrInvalidKey",
			key:     "relay_url",
			value:   "wss://example.com",
			wantErr: appsetting.ErrInvalidKey,
		},
		{
			// flow:#13/E17
			name:    "名前が決まった名前にない foo なら ErrInvalidKey",
			key:     "foo",
			value:   "x",
			wantErr: appsetting.ErrInvalidKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := appsetting.New(tt.key, tt.value)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Key().String() != tt.key || got.Value() != tt.value {
				t.Errorf("New() = (%s, %s), want (%s, %s)", got.Key(), got.Value(), tt.key, tt.value)
			}
		})
	}
}

// absPath は、ちょうど n 文字の絶対パスを作る。
func absPath(n int) string {
	root := string(filepath.Separator)
	return root + strings.Repeat("あ", n-len([]rune(root)))
}
