package requestlog_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
)

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		level       requestlog.Level
		message     string
		wantMessage string
		wantErr     error
	}{
		{name: "1行はそのまま", level: requestlog.LevelInfo, message: "台本を書きます", wantMessage: "台本を書きます"},
		{name: "改行と続く空白は1つのスペースにする", level: requestlog.LevelWarn, message: " a\n  b\r\nc ", wantMessage: "a b c"},
		{
			name: "2000 文字ちょうどはそのまま", level: requestlog.LevelError, message: strings.Repeat("あ", 2000),
			wantMessage: strings.Repeat("あ", 2000),
		},
		{
			name: "2001 文字は 2000 文字に切り詰める", level: requestlog.LevelError, message: strings.Repeat("あ", 2001),
			wantMessage: strings.Repeat("あ", 2000),
		},
		{
			name:    "空なら ErrInvalidMessage",
			level:   requestlog.LevelInfo,
			message: " \n",
			wantErr: requestlog.ErrInvalidMessage,
		},
		{name: "決まった重さでなければ ErrInvalidLevel", level: "debug", message: "a", wantErr: requestlog.ErrInvalidLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			id := request.NewID()

			got, err := requestlog.New(id, tt.level, tt.message, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.RequestID() != id || got.Level() != tt.level || got.Message() != tt.wantMessage ||
				!got.At().Equal(now) || got.Seq() != 0 {
				t.Errorf("New() = %+v", got)
			}
		})
	}
}
