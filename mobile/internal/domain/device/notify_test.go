package device_test

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// 状態は上から順に当てる。オフ・許可が無い・宛先を取れない・つないでいないなら受けない、置けていなければ準備中、置けたら受け取る。
func TestJudgeNotify(t *testing.T) {
	t.Parallel()

	const token = "fcm:registration-token.0123"

	// ready は、受け取るときの事実。各行はここから1つだけ変える
	ready := device.NotifyFacts{
		Enabled: true, PermissionKnown: true, Permitted: true, Paired: true, LatestToken: token, RegisteredToken: token,
	}

	tests := []struct {
		name       string
		change     func(f *device.NotifyFacts)
		wantState  device.NotifyState
		wantReason device.NotifyReason
	}{
		{
			name:       "置けたら受け取る",
			change:     func(*device.NotifyFacts) {},
			wantState:  device.NotifyOn,
			wantReason: device.NotifyReasonNone,
		},
		{
			name:       "オフなら受けない",
			change:     func(f *device.NotifyFacts) { f.Enabled = false },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonDisabled,
		},
		{
			name:       "オフの値を取り次ぎ役に置けていなければ準備中",
			change:     func(f *device.NotifyFacts) { f.Enabled, f.RegisteredToken = false, "" },
			wantState:  device.NotifyPreparing,
			wantReason: device.NotifyReasonNotSent,
		},
		{
			name:       "オフで、この起動の宛先をまだ受けていなければ受けない",
			change:     func(f *device.NotifyFacts) { f.Enabled, f.LatestToken, f.RegisteredToken = false, "", "" },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonDisabled,
		},
		{
			name:       "オフで、つないでいなければ受けない",
			change:     func(f *device.NotifyFacts) { f.Enabled, f.Paired, f.RegisteredToken = false, false, "" },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonDisabled,
		},
		{
			name:       "オフは許可が無いより先に当てる",
			change:     func(f *device.NotifyFacts) { f.Enabled, f.Permitted = false, false },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonDisabled,
		},
		{
			name:       "許可が無ければ受けない",
			change:     func(f *device.NotifyFacts) { f.Permitted = false },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonNotPermitted,
		},
		{
			name:       "許可が無いのは宛先を取れないより先に当てる",
			change:     func(f *device.NotifyFacts) { f.Permitted, f.TokenFailed = false, true },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonNotPermitted,
		},
		{
			name:       "宛先を取れなければ受けない",
			change:     func(f *device.NotifyFacts) { f.TokenFailed, f.LatestToken = true, "" },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonNoDestination,
		},
		{
			name:       "宛先を取れないのはつないでいないより先に当てる",
			change:     func(f *device.NotifyFacts) { f.TokenFailed, f.Paired = true, false },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonNoDestination,
		},
		{
			name:       "つないでいなければ受けない",
			change:     func(f *device.NotifyFacts) { f.Paired, f.RegisteredToken = false, "" },
			wantState:  device.NotifyOff,
			wantReason: device.NotifyReasonNotPaired,
		},
		{
			name:       "許可をまだ受けていなければ、許可では止めない",
			change:     func(f *device.NotifyFacts) { f.PermissionKnown, f.Permitted = false, false },
			wantState:  device.NotifyOn,
			wantReason: device.NotifyReasonNone,
		},
		{
			name:       "トークンをまだ受けていなければ準備中",
			change:     func(f *device.NotifyFacts) { f.LatestToken = "" },
			wantState:  device.NotifyPreparing,
			wantReason: device.NotifyReasonWaitingDestination,
		},
		{
			name:       "今の値で置けていなければ準備中",
			change:     func(f *device.NotifyFacts) { f.RegisteredToken = "" },
			wantState:  device.NotifyPreparing,
			wantReason: device.NotifyReasonNotSent,
		},
		{
			name:       "前のトークンで置いたままなら準備中",
			change:     func(f *device.NotifyFacts) { f.RegisteredToken = "fcm:old-registration.0123" },
			wantState:  device.NotifyPreparing,
			wantReason: device.NotifyReasonNotSent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := ready
			tt.change(&f)

			state, reason := device.JudgeNotify(f)
			if state != tt.wantState || reason != tt.wantReason {
				t.Errorf("device.JudgeNotify() = (%q, %q), want (%q, %q)", state, reason, tt.wantState, tt.wantReason)
			}
		})
	}
}
