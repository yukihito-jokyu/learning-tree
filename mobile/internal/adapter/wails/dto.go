package wails

import "github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"

// PairDeviceRequest は、コードでスマホをつなぐときの入力。
type PairDeviceRequest struct {
	Code string `json:"code"`
}

// DeviceResponse は、画面に返すこのスマホのつなぎ込みの状態。鍵は渡さない。
type DeviceResponse struct {
	Paired bool `json:"paired"`
}

func newDeviceResponse(out *usecase.DeviceOutput) DeviceResponse {
	return DeviceResponse{Paired: out.Paired}
}
