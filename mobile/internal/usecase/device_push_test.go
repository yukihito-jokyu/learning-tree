package usecase

import (
	"errors"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

const (
	// newFCM・oldFCM は FCM のトークンの形の値。
	newFCM = "fcm:new-registration.0123"
	oldFCM = "fcm:old-registration.0123"
)

// FCM のトークンは、つないであって保管の push_token と違うときだけ取り次ぎ役に置き、置けたら保管の push_token を置き直す
// （設計書「知らせの受け取りを登録する」、data.md の phone_storage の push_token）。
func TestDeviceUsecase_RegisterPush(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		store         *fakeDeviceStore
		pushErr       error
		input         string
		wantPushed    []RegisterPushParams
		wantPushToken string // 保管に残る push_token。つなぎ込みが無ければ見ない
		wantDeleted   int
		wantErr       error
	}{
		{
			name:          "つないであって新しいトークンなら送り、保管に置く",
			store:         &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			input:         newFCM,
			wantPushed:    []RegisterPushParams{pushedAll(newFCM)},
			wantPushToken: newFCM,
		},
		{
			name: "トークンが変わったら送り直す",
			store: &fakeDeviceStore{
				device: device.Reconstruct(testDeviceID, testDeviceToken, oldFCM),
			},
			input:         newFCM,
			wantPushed:    []RegisterPushParams{pushedAll(newFCM)},
			wantPushToken: newFCM,
		},
		{
			name:          "保管と同じトークンなら送らない",
			store:         &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, newFCM)},
			input:         newFCM,
			wantPushToken: newFCM,
		},
		{
			name:  "つないでいなければ送らない",
			store: &fakeDeviceStore{},
			input: newFCM,
		},
		{
			name:        "鍵を断られたら端末の鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pushErr:     device.ErrUnauthorized,
			input:       newFCM,
			wantPushed:  []RegisterPushParams{pushedAll(newFCM)},
			wantDeleted: 1,
			wantErr:     device.ErrUnauthorized,
		},
		{
			name: "取り次ぎ役が答えなければ、つなぎ込みを残し、push_token は置かない（次の起動で送り直す）",
			store: &fakeDeviceStore{
				device: device.Reconstruct(testDeviceID, testDeviceToken, oldFCM),
			},
			pushErr:       ErrRelayUnavailable,
			input:         newFCM,
			wantPushed:    []RegisterPushParams{pushedAll(newFCM)},
			wantPushToken: oldFCM,
			wantErr:       ErrRelayUnavailable,
		},
		{
			name:    "形の違うトークンは送らない",
			store:   &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			input:   "short",
			wantErr: device.ErrInvalidPushToken,
		},
		{
			name:    "保管のエラーは包んで返す",
			store:   &fakeDeviceStore{err: errBroken},
			input:   newFCM,
			wantErr: errBroken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			relay := &fakeRelayClient{pushErr: tt.pushErr}
			uc := NewDeviceUsecase(tt.store, relay, &fakePCClient{}, testDeviceName)

			err := uc.RegisterPush(t.Context(), RegisterPushDeviceInput{PushToken: tt.input})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(relay.pushed, tt.wantPushed) {
				t.Errorf("pushed = %+v, want %+v", relay.pushed, tt.wantPushed)
			}

			if tt.store.deleted != tt.wantDeleted {
				t.Errorf("deleted = %d, want %d", tt.store.deleted, tt.wantDeleted)
			}

			if tt.store.device != nil && tt.store.device.PushToken() != tt.wantPushToken {
				t.Errorf("push token = %q, want %q", tt.store.device.PushToken(), tt.wantPushToken)
			}
		})
	}
}

// つないだときは、つなぐ前に受けていたトークンを送る。送れなくてもつないだままにし、鍵を断られたときだけ鍵を消して誤りを返す。
func TestDeviceUsecase_Pair_registersPush(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		received      bool // つなぐ前に FCM のトークンを受けていたか
		pushErr       error
		wantPushed    []RegisterPushParams
		wantPaired    bool
		wantPushToken string
		wantErr       error
	}{
		{
			name:          "受けていたトークンを送り、保管に置く",
			received:      true,
			wantPushed:    []RegisterPushParams{pushedAll(newFCM)},
			wantPaired:    true,
			wantPushToken: newFCM,
		},
		{
			name:       "トークンをまだ受けていなければ送らない",
			wantPaired: true,
		},
		{
			name:       "送れなくてもつないだままにする",
			received:   true,
			pushErr:    ErrRelayUnavailable,
			wantPushed: []RegisterPushParams{pushedAll(newFCM)},
			wantPaired: true,
		},
		{
			name:       "鍵を断られたら鍵を消して誤りを返す",
			received:   true,
			pushErr:    device.ErrUnauthorized,
			wantPushed: []RegisterPushParams{pushedAll(newFCM)},
			wantErr:    device.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			store := &fakeDeviceStore{}
			relay := &fakeRelayClient{
				device:  device.Reconstruct(testDeviceID, testDeviceToken, ""),
				pushErr: tt.pushErr,
			}
			uc := NewDeviceUsecase(store, relay, &fakePCClient{}, testDeviceName)

			if tt.received {
				if err := uc.RegisterPush(t.Context(), RegisterPushDeviceInput{PushToken: newFCM}); err != nil {
					t.Fatalf("register push before pairing: %v", err)
				}
			}

			got, err := uc.Pair(t.Context(), PairDeviceInput{Code: "482913"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && !got.Paired {
				t.Errorf("output = %+v, want paired", *got)
			}

			checkPushed(
				t,
				relay,
				store,
				pushWant{pushed: tt.wantPushed, paired: tt.wantPaired, pushToken: tt.wantPushToken},
			)
		})
	}
}

// 登録を送っている間に外しても、外した後に登録の結果で鍵を書き戻さない（PR #292 の見直しの指摘）。
func TestDeviceUsecase_RegisterPush_unpairWhileSending(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	release := make(chan struct{})
	store := &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")}
	relay := &fakeRelayClient{pushStarted: started, pushRelease: release}
	uc := NewDeviceUsecase(store, relay, &fakePCClient{}, testDeviceName)

	registered := make(chan error, 1)

	go func() { registered <- uc.RegisterPush(t.Context(), RegisterPushDeviceInput{PushToken: newFCM}) }()

	<-started

	unpaired := make(chan error, 1)

	go func() {
		_, err := uc.Unpair(t.Context())
		unpaired <- err
	}()

	close(release)

	if err := <-registered; err != nil {
		t.Fatalf("register push: %v", err)
	}

	if err := <-unpaired; err != nil {
		t.Fatalf("unpair: %v", err)
	}

	if store.device != nil {
		t.Errorf("device is stored after unpair, want deleted")
	}
}

// pushedAll は、作成が終わったときと失敗したときの両方を知らせる登録。
func pushedAll(token string) RegisterPushParams {
	return RegisterPushParams{PushToken: token, NotifyDone: true, NotifyFailed: true}
}

// pushWant は、取り次ぎ役へ送った登録と、保管に残るつなぎ込みの有無と push_token の期待値。
type pushWant struct {
	pushed    []RegisterPushParams
	paired    bool
	pushToken string
}

// checkPushed は、取り次ぎ役へ送った登録と、保管に残ったつなぎ込みと push_token を確かめる。
func checkPushed(t *testing.T, relay *fakeRelayClient, store *fakeDeviceStore, want pushWant) {
	t.Helper()

	if !slices.Equal(relay.pushed, want.pushed) {
		t.Errorf("pushed = %+v, want %+v", relay.pushed, want.pushed)
	}

	if (store.device != nil) != want.paired {
		t.Errorf("stored = %v, want paired %v", store.device != nil, want.paired)
	}

	if store.device != nil && store.device.PushToken() != want.pushToken {
		t.Errorf("push token = %q, want %q", store.device.PushToken(), want.pushToken)
	}
}
