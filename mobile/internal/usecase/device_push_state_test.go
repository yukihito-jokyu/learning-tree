package usecase

import "testing"

// 知らせを受けられるかは、Java から最後に受けた値だけを返す。まだ受けていなければ Reported が false になる。
func TestDeviceUsecase_GetPushState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		reports []ReportPushStateDeviceInput
		want    DevicePushStateOutput
	}{
		{name: "まだ受けていなければ Reported は false", want: DevicePushStateOutput{}},
		{
			name:    "許可があってトークンを取れた",
			reports: []ReportPushStateDeviceInput{{Permitted: true}},
			want:    DevicePushStateOutput{Reported: true, Permitted: true},
		},
		{
			name:    "許可が無い",
			reports: []ReportPushStateDeviceInput{{Permitted: false}},
			want:    DevicePushStateOutput{Reported: true},
		},
		{
			name:    "トークンを取れなかった",
			reports: []ReportPushStateDeviceInput{{Permitted: true, TokenFailed: true}},
			want:    DevicePushStateOutput{Reported: true, Permitted: true, TokenFailed: true},
		},
		{
			name:    "2回受けたら後の値を返す（設定で許可を戻して画面に戻った）",
			reports: []ReportPushStateDeviceInput{{Permitted: false}, {Permitted: true}},
			want:    DevicePushStateOutput{Reported: true, Permitted: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewDeviceUsecase(&fakeDeviceStore{}, &fakeRelayClient{}, &fakePCClient{}, testDeviceName)
			for _, r := range tt.reports {
				uc.ReportPushState(t.Context(), r)
			}

			if got := uc.GetPushState(t.Context()); *got != tt.want {
				t.Errorf("GetPushState() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}
