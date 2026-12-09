package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

var youtubeScopes = []string{youtubeaccount.ScopeUpload, youtubeaccount.ScopeManage}

func TestYouTubeAccountUsecase_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		store   *fakeCredentialStore
		want    YouTubeAccountOutput
		wantErr error
	}{
		{name: "何も置いていなければ、どちらも無い", store: &fakeCredentialStore{}},
		{
			name:  "クライアントだけ置いてあれば、つないでいない",
			store: &fakeCredentialStore{client: youtubeaccount.ReconstructClient("id", "secret")},
			want:  YouTubeAccountOutput{ClientSaved: true},
		},
		{
			name: "鍵があれば、つないだチャンネルの名前を返す",
			store: &fakeCredentialStore{
				client:  youtubeaccount.ReconstructClient("id", "secret"),
				account: youtubeaccount.Reconstruct("refresh", "UC1", "学習チャンネル"),
			},
			want: YouTubeAccountOutput{ClientSaved: true, Connected: true, ChannelTitle: "学習チャンネル"},
		},
		{name: "保管を読めなければエラーを包んで返す", store: &fakeCredentialStore{findErr: errFake}, wantErr: errFake},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewYouTubeAccountUsecase(tt.store, &fakeYouTubeClient{})

			got, err := uc.Get(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestYouTubeAccountUsecase_SaveClient(t *testing.T) {
	t.Parallel()

	old := youtubeaccount.ReconstructClient("old", "old-secret")
	picked := youtubeaccount.ReconstructClient("new", "new-secret")

	tests := []struct {
		name       string
		store      *fakeCredentialStore
		youtube    *fakeYouTubeClient
		want       YouTubeAccountOutput
		wantClient *youtubeaccount.Client
		wantErr    error
	}{
		{
			name:       "読めたクライアントで置き換える",
			store:      &fakeCredentialStore{client: old},
			youtube:    &fakeYouTubeClient{fileClient: picked},
			want:       YouTubeAccountOutput{ClientSaved: true},
			wantClient: picked,
		},
		{
			name:       "JSON が無いか形が違えば ErrClientMissing で、前のクライアントを残す",
			store:      &fakeCredentialStore{client: old},
			youtube:    &fakeYouTubeClient{readErr: youtubeaccount.ErrClientMissing},
			wantClient: old,
			wantErr:    youtubeaccount.ErrClientMissing,
		},
		{
			name:       "保管に書けなければエラーを包んで返す",
			store:      &fakeCredentialStore{saveErr: errFake},
			youtube:    &fakeYouTubeClient{fileClient: picked},
			wantClient: nil,
			wantErr:    errFake,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewYouTubeAccountUsecase(tt.store, tt.youtube)

			got, err := uc.SaveClient(t.Context(), SaveClientYouTubeAccountInput{Path: "/tmp/client.json"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.store.client != tt.wantClient {
				t.Errorf("client = %+v, want %+v", tt.store.client, tt.wantClient)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestYouTubeAccountUsecase_Connect(t *testing.T) {
	t.Parallel()

	client := youtubeaccount.ReconstructClient("id", "secret")
	previous := youtubeaccount.Reconstruct("old-refresh", "UC1", "前のチャンネル")
	grant := &YouTubeGrant{RefreshToken: "refresh", AccessToken: "access", Scopes: youtubeScopes}
	uploadOnly := &YouTubeGrant{
		RefreshToken: "refresh",
		AccessToken:  "access",
		Scopes:       []string{youtubeaccount.ScopeUpload},
	}
	failed := &YouTubeError{Reason: "token exchange: status 400"}
	forbidden := &YouTubeError{Reason: "channels.list: status 403"}
	connected := ConnectYouTubeAccountOutput{ClientSaved: true, Connected: true, ChannelTitle: "学習チャンネル"}

	tests := []struct {
		name             string
		store            *fakeCredentialStore
		youtube          *fakeYouTubeClient
		want             ConnectYouTubeAccountOutput
		wantAuthorized   int
		wantChannelReads int
		wantRevoked      []string
		wantAccount      *youtubeaccount.Account
		canceled         bool // 画面が呼び出しを取り消した後に、許可の答えが戻った形
		wantErr          error
	}{
		{
			name:             "許可を得たら鍵とチャンネルの ID と名前を置く",
			store:            &fakeCredentialStore{client: client},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			want:             connected,
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantAccount:      youtubeaccount.Reconstruct("refresh", "UC2", "学習チャンネル"),
		},
		{
			name:             "同じチャンネルにつなぎ直したら、前の鍵を取り消さずに置き換える",
			store:            &fakeCredentialStore{client: client, account: previous},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC1", title: "学習チャンネル"},
			want:             connected,
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantAccount:      youtubeaccount.Reconstruct("refresh", "UC1", "学習チャンネル"),
		},
		{
			name:             "別のチャンネルにつなぎ直したら、新しい鍵を置いてから前の鍵を取り消す",
			store:            &fakeCredentialStore{client: client, account: previous},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			want:             connected,
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantRevoked:      []string{"old-refresh"},
			wantAccount:      youtubeaccount.Reconstruct("refresh", "UC2", "学習チャンネル"),
		},
		{
			name:  "別のチャンネルで前の鍵を取り消せなくても新しい鍵は置き、PreviousRevokeFailed で知らせる",
			store: &fakeCredentialStore{client: client, account: previous},
			youtube: &fakeYouTubeClient{
				grant:     grant,
				channelID: "UC2",
				title:     "学習チャンネル",
				revokeErr: errFake,
			},
			want: ConnectYouTubeAccountOutput{
				ClientSaved:          true,
				Connected:            true,
				ChannelTitle:         "学習チャンネル",
				PreviousRevokeFailed: true,
			},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantRevoked:      []string{"old-refresh"},
			wantAccount:      youtubeaccount.Reconstruct("refresh", "UC2", "学習チャンネル"),
		},
		{
			name:             "画面が呼び出しを取り消していても、新しい鍵を置いた後は前の鍵を取り消し切る",
			store:            &fakeCredentialStore{client: client, account: previous},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			want:             connected,
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantRevoked:      []string{"old-refresh"},
			wantAccount:      youtubeaccount.Reconstruct("refresh", "UC2", "学習チャンネル"),
			canceled:         true,
		},
		{
			name: "前のチャンネルの ID が分からなければ、取り消さずに置き換える",
			store: &fakeCredentialStore{
				client:  client,
				account: youtubeaccount.Reconstruct("old-refresh", "", "前"),
			},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC1", title: "学習チャンネル"},
			want:             connected,
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantAccount:      youtubeaccount.Reconstruct("refresh", "UC1", "学習チャンネル"),
		},
		{
			name:           "クライアントが無ければブラウザーを開かずに ErrClientMissing",
			store:          &fakeCredentialStore{},
			youtube:        &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			wantAuthorized: 0,
			wantErr:        youtubeaccount.ErrClientMissing,
		},
		{
			name:           "学習者がやめたら ErrYouTubeCanceled で、前のアカウントを残す",
			store:          &fakeCredentialStore{client: client, account: previous},
			youtube:        &fakeYouTubeClient{authErr: ErrYouTubeCanceled},
			wantAuthorized: 1,
			wantAccount:    previous,
			wantErr:        ErrYouTubeCanceled,
		},
		{
			name:           "学習者が拒否したら ErrYouTubeDenied",
			store:          &fakeCredentialStore{client: client},
			youtube:        &fakeYouTubeClient{authErr: ErrYouTubeDenied},
			wantAuthorized: 1,
			wantErr:        ErrYouTubeDenied,
		},
		{
			name:           "鍵に換えられなければ YouTubeError を包んで返す",
			store:          &fakeCredentialStore{client: client},
			youtube:        &fakeYouTubeClient{authErr: failed},
			wantAuthorized: 1,
			wantErr:        failed,
		},
		{
			name:           "前があって範囲が足りなければ、チャンネルを読まず、新しい鍵を取り消さずに捨てて前を残す",
			store:          &fakeCredentialStore{client: client, account: previous},
			youtube:        &fakeYouTubeClient{grant: uploadOnly, channelErr: forbidden},
			wantAuthorized: 1,
			wantAccount:    previous,
			wantErr:        youtubeaccount.ErrScopeMissing,
		},
		{
			name:           "前が無くて範囲が足りなければ、チャンネルを読まずに新しい鍵を取り消す",
			store:          &fakeCredentialStore{client: client},
			youtube:        &fakeYouTubeClient{grant: uploadOnly, channelErr: forbidden},
			wantAuthorized: 1,
			wantRevoked:    []string{"refresh"},
			wantErr:        youtubeaccount.ErrScopeMissing,
		},
		{
			name:           "前が無くて新しい鍵を取り消せなくても ErrScopeMissing",
			store:          &fakeCredentialStore{client: client},
			youtube:        &fakeYouTubeClient{grant: uploadOnly, revokeErr: errFake},
			wantAuthorized: 1,
			wantRevoked:    []string{"refresh"},
			wantErr:        youtubeaccount.ErrScopeMissing,
		},
		{
			name:             "前があってチャンネルが無ければ、新しい鍵を取り消さずに捨てて前を残す",
			store:            &fakeCredentialStore{client: client, account: previous},
			youtube:          &fakeYouTubeClient{grant: grant, channelErr: ErrYouTubeNoChannel},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantAccount:      previous,
			wantErr:          ErrYouTubeNoChannel,
		},
		{
			name:             "前が無くてチャンネルが無ければ、新しい鍵を取り消す",
			store:            &fakeCredentialStore{client: client},
			youtube:          &fakeYouTubeClient{grant: grant, channelErr: ErrYouTubeNoChannel},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantRevoked:      []string{"refresh"},
			wantErr:          ErrYouTubeNoChannel,
		},
		{
			name:             "前があってチャンネルの名前が空なら、ErrInvalidChannelTitle を包んで返し、新しい鍵を捨てて前を残す",
			store:            &fakeCredentialStore{client: client, account: previous},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: ""},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantAccount:      previous,
			wantErr:          youtubeaccount.ErrInvalidChannelTitle,
		},
		{
			name:             "前が無くてチャンネルの名前が空なら、新しい鍵を取り消す",
			store:            &fakeCredentialStore{client: client},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: ""},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantRevoked:      []string{"refresh"},
			wantErr:          youtubeaccount.ErrInvalidChannelTitle,
		},
		{
			name:           "前のアカウントを読めなければ、チャンネルを読まず、新しい鍵を取り消さずにエラーを包んで返す",
			store:          &fakeCredentialStore{client: client, account: previous, accountErr: errFake},
			youtube:        &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			wantAuthorized: 1,
			wantAccount:    previous,
			wantErr:        errFake,
		},
		{
			name:             "前があって保管に書けなければ、新しい鍵も前の鍵も取り消さない",
			store:            &fakeCredentialStore{client: client, account: previous, saveErr: errFake},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantAccount:      previous,
			wantErr:          errFake,
		},
		{
			name:             "前が無くて保管に書けなければ、新しい鍵を取り消す",
			store:            &fakeCredentialStore{client: client, saveErr: errFake},
			youtube:          &fakeYouTubeClient{grant: grant, channelID: "UC2", title: "学習チャンネル"},
			wantAuthorized:   1,
			wantChannelReads: 1,
			wantRevoked:      []string{"refresh"},
			wantErr:          errFake,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewYouTubeAccountUsecase(tt.store, tt.youtube)

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			if tt.canceled {
				cancel()
			}

			got, err := uc.Connect(ctx)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			assertConnectCalls(t, tt.youtube, tt.wantAuthorized, tt.wantChannelReads, tt.wantRevoked)
			assertAccount(t, tt.store.account, tt.wantAccount)

			if tt.wantErr != nil {
				return
			}

			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestYouTubeAccountUsecase_Disconnect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		store       *fakeCredentialStore
		revokeErr   error
		want        DisconnectYouTubeAccountOutput
		wantRevoked []string
		wantDeleted int
		wantErr     error
	}{
		{
			name:        "鍵を Google に送ってから消す",
			store:       &fakeCredentialStore{account: youtubeaccount.Reconstruct("refresh", "UC1", "学習")},
			want:        DisconnectYouTubeAccountOutput{Revoked: true},
			wantRevoked: []string{"refresh"},
			wantDeleted: 1,
		},
		{
			name:        "Google に送れなくても手元の鍵は消し、Revoked を false で返す",
			store:       &fakeCredentialStore{account: youtubeaccount.Reconstruct("refresh", "UC1", "学習")},
			revokeErr:   errFake,
			want:        DisconnectYouTubeAccountOutput{Revoked: false},
			wantRevoked: []string{"refresh"},
			wantDeleted: 1,
		},
		{
			name:        "つないでいなければ何もしない",
			store:       &fakeCredentialStore{},
			want:        DisconnectYouTubeAccountOutput{Revoked: true},
			wantDeleted: 0,
		},
		{
			name: "保管から消せなければエラーを包んで返す",
			store: &fakeCredentialStore{
				account: youtubeaccount.Reconstruct("refresh", "UC1", "学習"),
				delErr:  errFake,
			},
			wantRevoked: []string{"refresh"},
			wantDeleted: 1,
			wantErr:     errFake,
		},
		{name: "保管を読めなければエラーを包んで返す", store: &fakeCredentialStore{findErr: errFake}, wantErr: errFake},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			youtube := &fakeYouTubeClient{revokeErr: tt.revokeErr}
			uc := NewYouTubeAccountUsecase(tt.store, youtube)

			got, err := uc.Disconnect(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(youtube.revoked, tt.wantRevoked) || tt.store.deleted != tt.wantDeleted {
				t.Errorf(
					"revoked %v, deleted %d; want %v, %d",
					youtube.revoked,
					tt.store.deleted,
					tt.wantRevoked,
					tt.wantDeleted,
				)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// assertConnectCalls は、ブラウザーで許可を求めた回数と、チャンネルを読んだ回数と、取り消した鍵を確かめる。
func assertConnectCalls(
	t *testing.T, youtube *fakeYouTubeClient, wantAuthorized, wantChannelReads int, wantRevoked []string,
) {
	t.Helper()

	if len(youtube.authorized) != wantAuthorized || youtube.channelReads != wantChannelReads {
		t.Errorf(
			"authorized %d, channel reads %d; want %d, %d",
			len(youtube.authorized),
			youtube.channelReads,
			wantAuthorized,
			wantChannelReads,
		)
	}

	if !slices.Equal(youtube.revoked, wantRevoked) {
		t.Errorf("revoked %v, want %v", youtube.revoked, wantRevoked)
	}
}

// assertAccount は、保管に残ったアカウントを確かめる。
func assertAccount(t *testing.T, got, want *youtubeaccount.Account) {
	t.Helper()

	same := got == want
	if got != nil && want != nil {
		same = *got == *want
	}

	if !same {
		t.Errorf("account = %+v, want %+v", got, want)
	}
}
