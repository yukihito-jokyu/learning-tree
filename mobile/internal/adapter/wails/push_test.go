package wails

import (
	"context"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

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
			NewPushTokenListener(uc).Handler(t.Context())(&application.CustomEvent{Name: EventPushToken, Data: tt.data})

			if !slices.Equal(uc.got, tt.want) {
				t.Errorf("registered = %q, want %q", uc.got, tt.want)
			}
		})
	}
}
