package wails

import (
	"context"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

type fakePushRegisterer struct {
	got []string
}

func (f *fakePushRegisterer) RegisterPush(_ context.Context, in usecase.RegisterPushDeviceInput) error {
	f.got = append(f.got, in.PushToken)

	return nil
}

// Java の emitEvent の JSON は、Wails が map[string]any にして渡す。token を読めなければ空のまま渡し、中核が形の誤りとして断る。
func TestPushTokenListener_Handle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data any
		want []string
	}{
		{name: "token を渡す", data: map[string]any{"token": "fcm:abc"}, want: []string{"fcm:abc"}},
		{name: "token が無ければ空を渡す", data: map[string]any{}, want: []string{""}},
		{name: "中身が JSON でなければ空を渡す", data: nil, want: []string{""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakePushRegisterer{}
			NewPushTokenListener(uc).Handle(t.Context(), tt.data)

			if !slices.Equal(uc.got, tt.want) {
				t.Errorf("registered = %q, want %q", uc.got, tt.want)
			}
		})
	}
}

type fakePushStateReporter struct {
	got []usecase.ReportPushStateDeviceInput
}

func (f *fakePushStateReporter) ReportPushState(_ context.Context, in usecase.ReportPushStateDeviceInput) {
	f.got = append(f.got, in)
}

// push_state の2つの値が真偽値のときだけ中核に渡す。形が違えば渡さず、前に受けた値を残す。
func TestPushStateListener_Handle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data any
		want []usecase.ReportPushStateDeviceInput
	}{
		{
			name: "許可があってトークンを取れた",
			data: map[string]any{"permitted": true, "token_failed": false},
			want: []usecase.ReportPushStateDeviceInput{{Permitted: true}},
		},
		{
			name: "許可が無くトークンも取れなかった",
			data: map[string]any{"permitted": false, "token_failed": true},
			want: []usecase.ReportPushStateDeviceInput{{TokenFailed: true}},
		},
		{name: "token_failed が無ければ渡さない", data: map[string]any{"permitted": true}, want: nil},
		{name: "真偽値でなければ渡さない", data: map[string]any{"permitted": "true", "token_failed": false}, want: nil},
		{name: "中身が JSON でなければ渡さない", data: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakePushStateReporter{}
			NewPushStateListener(uc).Handle(t.Context(), tt.data)

			if !slices.Equal(uc.got, tt.want) {
				t.Errorf("reported = %+v, want %+v", uc.got, tt.want)
			}
		})
	}
}
