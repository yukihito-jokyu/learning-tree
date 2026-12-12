package usecase

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// 状態は、保管のスイッチの値とつなぎ込み、Java から受けた許可とトークンで決まる（domain の JudgeNotify）。
func TestDeviceUsecase_GetNotify(t *testing.T) {
	t.Parallel()

	permitted := &UpdatePushStateDeviceInput{Permitted: true}

	tests := []struct {
		name string
		env  notifyEnv
		want DeviceNotifyOutput
	}{
		{
			name: "今のトークンを置けていれば受け取る",
			env:  notifyEnv{store: paired(newFCM), token: newFCM, state: permitted},
			want: DeviceNotifyOutput{Enabled: true, State: "on"},
		},
		{
			name: "オフなら受けない",
			env: notifyEnv{
				store: &fakeDeviceStore{
					device:    device.Reconstruct(testDeviceID, testDeviceToken, newFCM),
					notifyOff: true,
				},
				token: newFCM,
				state: permitted,
			},
			want: DeviceNotifyOutput{Enabled: false, State: "off", Reason: "disabled"},
		},
		{
			name: "許可が無ければ受けない",
			env:  notifyEnv{store: paired(newFCM), token: newFCM, state: &UpdatePushStateDeviceInput{}},
			want: DeviceNotifyOutput{Enabled: true, State: "off", Reason: "not_permitted"},
		},
		{
			name: "トークンを取れなければ受けない",
			env:  notifyEnv{store: paired(""), state: &UpdatePushStateDeviceInput{Permitted: true, TokenFailed: true}},
			want: DeviceNotifyOutput{Enabled: true, State: "off", Reason: "no_destination"},
		},
		{
			name: "つないでいなければ受けない",
			env:  notifyEnv{store: &fakeDeviceStore{}, token: newFCM, state: permitted},
			want: DeviceNotifyOutput{Enabled: true, State: "off", Reason: "not_paired"},
		},
		{
			name: "トークンを待っていれば準備中",
			env:  notifyEnv{store: paired(""), state: permitted},
			want: DeviceNotifyOutput{Enabled: true, State: "preparing", Reason: "waiting_destination"},
		},
		{
			name: "今のトークンを置けていなければ準備中",
			env:  notifyEnv{store: paired(oldFCM), token: newFCM, state: permitted},
			want: DeviceNotifyOutput{Enabled: true, State: "preparing", Reason: "not_sent"},
		},
		{
			name: "Java からまだ受けていなければ、許可では止めない",
			env:  notifyEnv{store: paired(newFCM), token: newFCM},
			want: DeviceNotifyOutput{Enabled: true, State: "on"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := newNotifyUsecase(t, tt.env, &fakeRelayClient{})

			got, err := uc.GetNotify(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			if *got != tt.want {
				t.Errorf("GetNotify() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// 切り替えると値を置き、つないであれば宛先を残したまま両方の種類をその値で送る。送れなければ値を残して準備中にし、
// 次にトークンを受けたとき（次の起動）に送り直す。
func TestDeviceUsecase_UpdateNotify(t *testing.T) {
	t.Parallel()

	permitted := &UpdatePushStateDeviceInput{Permitted: true}
	off := RegisterPushParams{PushToken: newFCM, NotifyDone: false, NotifyFailed: false}

	tests := []updateNotifyCase{
		{
			name:          "オフにすると宛先を残して両方 false で送る",
			env:           notifyEnv{store: paired(newFCM), token: newFCM, state: permitted},
			enabled:       false,
			want:          DeviceNotifyOutput{Enabled: false, State: "off", Reason: "disabled"},
			wantPushed:    []RegisterPushParams{off},
			wantPushToken: newFCM,
			wantNotifyOff: true,
		},
		{
			name: "オンに戻すと両方 true で送り、受け取る",
			env: notifyEnv{
				store: &fakeDeviceStore{
					device:    device.Reconstruct(testDeviceID, testDeviceToken, newFCM),
					notifyOff: true,
				},
				token: newFCM,
				state: permitted,
			},
			enabled:       true,
			want:          DeviceNotifyOutput{Enabled: true, State: "on"},
			wantPushed:    []RegisterPushParams{pushedAll(newFCM)},
			wantPushToken: newFCM,
		},
		{
			name: "送れなければ値を残して準備中にする",
			env: notifyEnv{
				store: &fakeDeviceStore{
					device:    device.Reconstruct(testDeviceID, testDeviceToken, newFCM),
					notifyOff: true,
				},
				token: newFCM,
				state: permitted,
			},
			pushErr:       ErrRelayUnavailable,
			enabled:       true,
			want:          DeviceNotifyOutput{Enabled: true, State: "preparing", Reason: "not_sent"},
			wantPushed:    []RegisterPushParams{pushedAll(newFCM)},
			wantPushToken: "",
		},
		{
			name:          "オフを送れなければ、取り次ぎ役はまだ知らせるので準備中にする",
			env:           notifyEnv{store: paired(newFCM), token: newFCM, state: permitted},
			pushErr:       ErrRelayUnavailable,
			enabled:       false,
			want:          DeviceNotifyOutput{Enabled: false, State: "preparing", Reason: "not_sent"},
			wantPushed:    []RegisterPushParams{off},
			wantPushToken: "",
			wantNotifyOff: true,
		},
		{
			name:          "トークンをまだ受けていなければ送らず、受けたときに送る",
			env:           notifyEnv{store: paired(""), state: permitted},
			enabled:       false,
			want:          DeviceNotifyOutput{Enabled: false, State: "off", Reason: "disabled"},
			wantPushToken: "",
			wantNotifyOff: true,
		},
		{
			name:          "つないでいなければ値だけを置く",
			env:           notifyEnv{store: &fakeDeviceStore{}, token: newFCM, state: permitted},
			enabled:       false,
			want:          DeviceNotifyOutput{Enabled: false, State: "off", Reason: "disabled"},
			wantNotifyOff: true,
		},
		{
			name:        "鍵を断られたら鍵を消し、つないでいない状態を返す",
			env:         notifyEnv{store: paired(newFCM), token: newFCM, state: permitted},
			pushErr:     device.ErrUnauthorized,
			enabled:     true,
			want:        DeviceNotifyOutput{Enabled: true, State: "off", Reason: "not_paired"},
			wantPushed:  []RegisterPushParams{pushedAll(newFCM)},
			wantDeleted: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			relay := &fakeRelayClient{pushErr: tt.pushErr}
			uc := newNotifyUsecase(t, tt.env, relay)

			got, err := uc.UpdateNotify(t.Context(), UpdateNotifyDeviceInput{Enabled: tt.enabled})
			if err != nil {
				t.Fatal(err)
			}

			checkUpdateNotify(t, tt, got, relay.pushed)
		})
	}
}

// オフのまま送れなかった値は、次の起動でトークンを受けたときに、その値で送り直す。
func TestDeviceUsecase_RegisterPush_sendsNotifyValue(t *testing.T) {
	t.Parallel()

	store := &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, ""), notifyOff: true}
	relay := &fakeRelayClient{}
	uc := NewDeviceUsecase(store, relay, &fakePCClient{}, testDeviceName)

	if err := uc.RegisterPush(t.Context(), RegisterPushDeviceInput{PushToken: newFCM}); err != nil {
		t.Fatal(err)
	}

	want := []RegisterPushParams{{PushToken: newFCM, NotifyDone: false, NotifyFailed: false}}
	if !slices.Equal(relay.pushed, want) {
		t.Errorf("pushed = %+v, want %+v", relay.pushed, want)
	}
}

// 保管を読めなければ誤りを返す。
func TestDeviceUsecase_GetNotify_storeError(t *testing.T) {
	t.Parallel()

	errBroken := errors.New("broken")
	uc := NewDeviceUsecase(&fakeDeviceStore{err: errBroken}, &fakeRelayClient{}, &fakePCClient{}, testDeviceName)

	if _, err := uc.GetNotify(t.Context()); !errors.Is(err, errBroken) {
		t.Errorf("err = %v, want %v", err, errBroken)
	}
}

// 保管を読み書きできなければ、どの port の誤りかが分かる形で包んで返す。
func TestDeviceUsecase_notifyStoreErrors(t *testing.T) {
	t.Parallel()

	errBroken := errors.New("broken")

	tests := []struct {
		name    string
		store   *fakeDeviceStore
		call    func(ctx context.Context, uc *DeviceUsecase) error
		wantMsg string
	}{
		{
			name: "UpdateNotify で値を置けない",
			store: &fakeDeviceStore{
				device:        device.Reconstruct(testDeviceID, testDeviceToken, newFCM),
				saveNotifyErr: errBroken,
			},
			call:    updateNotifyOff,
			wantMsg: "save notify: broken",
		},
		{
			name: "UpdateNotify でつなぎ込みを読めない",
			store: &fakeDeviceStore{
				device:  device.Reconstruct(testDeviceID, testDeviceToken, newFCM),
				loadErr: errBroken,
			},
			call:    updateNotifyOff,
			wantMsg: "load device: broken",
		},
		{
			name: "UpdateNotify でつなぎ込みを書けない",
			store: &fakeDeviceStore{
				device:  device.Reconstruct(testDeviceID, testDeviceToken, newFCM),
				saveErr: errBroken,
			},
			call:    updateNotifyOff,
			wantMsg: "save device: broken",
		},
		{
			name:  "Pair で値を読めない",
			store: &fakeDeviceStore{loadNotifyErr: errBroken},
			call: func(ctx context.Context, uc *DeviceUsecase) error {
				_, err := uc.Pair(ctx, PairDeviceInput{Code: "482913"})
				return err
			},
			wantMsg: "load notify: broken",
		},
		{
			name: "RegisterPush で値を読めない",
			store: &fakeDeviceStore{
				device:        device.Reconstruct(testDeviceID, testDeviceToken, ""),
				loadNotifyErr: errBroken,
			},
			call: func(ctx context.Context, uc *DeviceUsecase) error {
				return uc.RegisterPush(ctx, RegisterPushDeviceInput{PushToken: newFCM})
			},
			wantMsg: "load notify: broken",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			relay := &fakeRelayClient{device: device.Reconstruct(testDeviceID, testDeviceToken, "")}
			uc := NewDeviceUsecase(tt.store, relay, &fakePCClient{}, testDeviceName)

			err := tt.call(t.Context(), uc)
			if !errors.Is(err, errBroken) || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("err = %v, want it to wrap %q", err, tt.wantMsg)
			}
		})
	}
}

func updateNotifyOff(ctx context.Context, uc *DeviceUsecase) error {
	_, err := uc.UpdateNotify(ctx, UpdateNotifyDeviceInput{Enabled: false})
	return err
}

// notifyEnv は、知らせの状態のテストの前提。token はこの起動で FCM から受けたトークン、state は Java から受けた値。
type notifyEnv struct {
	store *fakeDeviceStore
	token string
	state *UpdatePushStateDeviceInput
}

func newNotifyUsecase(t *testing.T, env notifyEnv, relay *fakeRelayClient) *DeviceUsecase {
	t.Helper()

	uc := NewDeviceUsecase(env.store, relay, &fakePCClient{}, testDeviceName)
	if env.state != nil {
		uc.UpdatePushState(t.Context(), *env.state)
	}

	if env.token != "" {
		// つないでいない保管で受けさせ、送らずにトークンだけを覚えさせる
		d := env.store.device
		env.store.device = nil

		if err := uc.RegisterPush(t.Context(), RegisterPushDeviceInput{PushToken: env.token}); err != nil {
			t.Fatal(err)
		}

		env.store.device = d
	}

	return uc
}

func paired(pushToken string) *fakeDeviceStore {
	return &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, pushToken)}
}

// updateNotifyCase は、UpdateNotify のテストの1行。
type updateNotifyCase struct {
	name          string
	env           notifyEnv
	pushErr       error
	enabled       bool
	want          DeviceNotifyOutput
	wantPushed    []RegisterPushParams
	wantPushToken string // 保管に残る push_token。つなぎ込みが無ければ見ない
	wantNotifyOff bool
	wantDeleted   int
}

// checkUpdateNotify は、UpdateNotify の答えと、送った登録と、保管に残った値を確かめる。
func checkUpdateNotify(t *testing.T, tt updateNotifyCase, got *DeviceNotifyOutput, pushed []RegisterPushParams) {
	t.Helper()

	if *got != tt.want {
		t.Errorf("UpdateNotify() = %+v, want %+v", *got, tt.want)
	}

	if !slices.Equal(pushed, tt.wantPushed) {
		t.Errorf("pushed = %+v, want %+v", pushed, tt.wantPushed)
	}

	if tt.env.store.notifyOff != tt.wantNotifyOff {
		t.Errorf("notifyOff = %v, want %v", tt.env.store.notifyOff, tt.wantNotifyOff)
	}

	if tt.env.store.deleted != tt.wantDeleted {
		t.Errorf("deleted = %d, want %d", tt.env.store.deleted, tt.wantDeleted)
	}

	if d := tt.env.store.device; d != nil && d.PushToken() != tt.wantPushToken {
		t.Errorf("push token = %q, want %q", d.PushToken(), tt.wantPushToken)
	}
}
