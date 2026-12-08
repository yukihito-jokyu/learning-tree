package usecase

import (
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
				account: youtubeaccount.Reconstruct("refresh", "学習チャンネル"),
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
	previous := youtubeaccount.Reconstruct("old-refresh", "前のチャンネル")
	grant := &YouTubeGrant{RefreshToken: "refresh", AccessToken: "access", Scopes: youtubeScopes}
	failed := &YouTubeError{Reason: "token exchange: status 400"}

	tests := []struct {
		name           string
		store          *fakeCredentialStore
		youtube        *fakeYouTubeClient
		want           YouTubeAccountOutput
		wantAuthorized int
		wantAccount    *youtubeaccount.Account
		wantErr        error
	}{
		{
			name:           "許可を得たら鍵とチャンネルの名前を置く",
			store:          &fakeCredentialStore{client: client},
			youtube:        &fakeYouTubeClient{grant: grant, title: "学習チャンネル"},
			want:           YouTubeAccountOutput{ClientSaved: true, Connected: true, ChannelTitle: "学習チャンネル"},
			wantAuthorized: 1,
			wantAccount:    youtubeaccount.Reconstruct("refresh", "学習チャンネル"),
		},
		{
			name:           "クライアントが無ければブラウザーを開かずに ErrClientMissing",
			store:          &fakeCredentialStore{},
			youtube:        &fakeYouTubeClient{grant: grant, title: "学習チャンネル"},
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
			name:  "範囲が足りなければ ErrScopeMissing で、鍵を置かない",
			store: &fakeCredentialStore{client: client},
			youtube: &fakeYouTubeClient{
				grant: &YouTubeGrant{
					RefreshToken: "refresh",
					AccessToken:  "access",
					Scopes:       []string{youtubeaccount.ScopeUpload},
				},
				title: "学習チャンネル",
			},
			wantAuthorized: 1,
			wantErr:        youtubeaccount.ErrScopeMissing,
		},
		{
			name:           "チャンネルが無ければ ErrYouTubeNoChannel で、鍵を置かない",
			store:          &fakeCredentialStore{client: client},
			youtube:        &fakeYouTubeClient{grant: grant, channelErr: ErrYouTubeNoChannel},
			wantAuthorized: 1,
			wantErr:        ErrYouTubeNoChannel,
		},
		{
			name:           "保管に書けなければエラーを包んで返す",
			store:          &fakeCredentialStore{client: client, saveErr: errFake},
			youtube:        &fakeYouTubeClient{grant: grant, title: "学習チャンネル"},
			wantAuthorized: 1,
			wantErr:        errFake,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewYouTubeAccountUsecase(tt.store, tt.youtube)

			got, err := uc.Connect(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			assertConnectCalls(t, tt.youtube, tt.wantAuthorized, tt.store.account, tt.wantAccount)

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
			store:       &fakeCredentialStore{account: youtubeaccount.Reconstruct("refresh", "学習")},
			want:        DisconnectYouTubeAccountOutput{Revoked: true},
			wantRevoked: []string{"refresh"},
			wantDeleted: 1,
		},
		{
			name:        "Google に送れなくても手元の鍵は消し、Revoked を false で返す",
			store:       &fakeCredentialStore{account: youtubeaccount.Reconstruct("refresh", "学習")},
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
				account: youtubeaccount.Reconstruct("refresh", "学習"),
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

// assertConnectCalls は、ブラウザーで許可を求めた回数と、保管に残ったアカウントを確かめる。
func assertConnectCalls(
	t *testing.T, youtube *fakeYouTubeClient, wantAuthorized int, got, want *youtubeaccount.Account,
) {
	t.Helper()

	if len(youtube.authorized) != wantAuthorized {
		t.Errorf("authorized %d times, want %d", len(youtube.authorized), wantAuthorized)
	}

	same := got == want
	if got != nil && want != nil {
		same = got.RefreshToken() == want.RefreshToken() && got.ChannelTitle() == want.ChannelTitle()
	}

	if !same {
		t.Errorf("account = %+v, want %+v", got, want)
	}
}
