package youtubeaccount_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

func TestNewClient(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		id         string
		secret     string
		wantID     string
		wantSecret string
		wantErr    error
	}{
		{name: "ID と秘密の値があれば作れる", id: "id", secret: "secret", wantID: "id", wantSecret: "secret"},
		{name: "前後の空白は除く", id: " id ", secret: "\tsecret\n", wantID: "id", wantSecret: "secret"},
		{name: "ID が空だと ErrClientMissing", id: " ", secret: "secret", wantErr: youtubeaccount.ErrClientMissing},
		{name: "秘密の値が空だと ErrClientMissing", id: "id", secret: "", wantErr: youtubeaccount.ErrClientMissing},
		{
			name:       "ちょうど512文字なら作れる",
			id:         strings.Repeat("a", 512),
			secret:     strings.Repeat("b", 512),
			wantID:     strings.Repeat("a", 512),
			wantSecret: strings.Repeat("b", 512),
		},
		{
			name:    "513文字だと ErrClientMissing",
			id:      strings.Repeat("a", 513),
			secret:  "secret",
			wantErr: youtubeaccount.ErrClientMissing,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := youtubeaccount.NewClient(tt.id, tt.secret)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != tt.wantID || got.Secret() != tt.wantSecret {
				t.Errorf("got (%q, %q), want (%q, %q)", got.ID(), got.Secret(), tt.wantID, tt.wantSecret)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	both := []string{youtubeaccount.ScopeUpload, youtubeaccount.ScopeManage}

	tests := []struct {
		name         string
		refreshToken string
		scopes       []string
		channelTitle string
		wantTitle    string
		wantErr      error
	}{
		{name: "2つの範囲を許可されていれば作れる", refreshToken: "r", scopes: both, channelTitle: "学習", wantTitle: "学習"},
		{
			name:         "ほかの範囲が混ざっていても作れる",
			refreshToken: "r",
			scopes:       []string{"openid", youtubeaccount.ScopeManage, youtubeaccount.ScopeUpload},
			channelTitle: " 学習 ",
			wantTitle:    "学習",
		},
		{
			name:         "youtube.upload が無いと ErrScopeMissing",
			refreshToken: "r",
			scopes:       []string{youtubeaccount.ScopeManage},
			channelTitle: "学習",
			wantErr:      youtubeaccount.ErrScopeMissing,
		},
		{
			name:         "youtube が無いと ErrScopeMissing",
			refreshToken: "r",
			scopes:       []string{youtubeaccount.ScopeUpload},
			channelTitle: "学習",
			wantErr:      youtubeaccount.ErrScopeMissing,
		},
		{
			name:         "範囲を先に確かめる（鍵が空でも ErrScopeMissing）",
			refreshToken: "",
			scopes:       nil,
			channelTitle: "学習",
			wantErr:      youtubeaccount.ErrScopeMissing,
		},
		{
			name:         "更新用の鍵が空だと ErrInvalidRefreshToken",
			refreshToken: "",
			scopes:       both,
			channelTitle: "学習",
			wantErr:      youtubeaccount.ErrInvalidRefreshToken,
		},
		{
			name:         "更新用の鍵が1025文字だと ErrInvalidRefreshToken",
			refreshToken: strings.Repeat("r", 1025),
			scopes:       both,
			channelTitle: "学習",
			wantErr:      youtubeaccount.ErrInvalidRefreshToken,
		},
		{
			name:         "更新用の鍵がちょうど1024文字なら作れる",
			refreshToken: strings.Repeat("r", 1024),
			scopes:       both,
			channelTitle: "学習",
			wantTitle:    "学習",
		},
		{
			name:         "チャンネルの名前が空だと ErrInvalidChannelTitle",
			refreshToken: "r",
			scopes:       both,
			channelTitle: " ",
			wantErr:      youtubeaccount.ErrInvalidChannelTitle,
		},
		{
			name:         "チャンネルの名前がちょうど100文字なら作れる",
			refreshToken: "r",
			scopes:       both,
			channelTitle: strings.Repeat("あ", 100),
			wantTitle:    strings.Repeat("あ", 100),
		},
		{
			name:         "チャンネルの名前が101文字だと ErrInvalidChannelTitle",
			refreshToken: "r",
			scopes:       both,
			channelTitle: strings.Repeat("あ", 101),
			wantErr:      youtubeaccount.ErrInvalidChannelTitle,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := youtubeaccount.New(tt.refreshToken, tt.scopes, tt.channelTitle)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ChannelTitle() != tt.wantTitle || got.RefreshToken() != tt.refreshToken {
				t.Errorf(
					"got (%q, %q), want (%q, %q)",
					got.RefreshToken(),
					got.ChannelTitle(),
					tt.refreshToken,
					tt.wantTitle,
				)
			}
		})
	}
}
