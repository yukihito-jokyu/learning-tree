package queuecontrol_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestQueueControl_Claim(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	id := request.NewID()

	tests := []struct {
		name        string
		row         queuecontrol.Record
		autoAdvance bool
		wantState   queuecontrol.RunState
		wantErr     error
	}{
		{
			name: "動いていて枠が空なら埋める", row: queuecontrol.Record{RunState: queuecontrol.RunStateActive},
			autoAdvance: true, wantState: queuecontrol.RunStateActive,
		},
		{
			name: "自動で進めないなら、埋めると同時に止める予約にする", row: queuecontrol.Record{RunState: queuecontrol.RunStateActive},
			wantState: queuecontrol.RunStateStopping,
		},
		{
			name:    "枠が埋まっていると ErrSlotTaken",
			row:     queuecontrol.Record{RunState: queuecontrol.RunStateActive, RunningRequestID: request.NewID()},
			wantErr: queuecontrol.ErrSlotTaken,
		},
		{
			name: "止まっていると ErrSlotTaken", row: queuecontrol.Record{RunState: queuecontrol.RunStateStopped},
			autoAdvance: true, wantErr: queuecontrol.ErrSlotTaken,
		},
		{
			name: "止める予約のときも ErrSlotTaken", row: queuecontrol.Record{RunState: queuecontrol.RunStateStopping},
			autoAdvance: true, wantErr: queuecontrol.ErrSlotTaken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q := queuecontrol.Reconstruct(tt.row)

			err := q.Claim(id, tt.autoAdvance, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Claim() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if q.RunningRequestID() != id || q.RunState() != tt.wantState || !q.UpdatedAt().Equal(now) || q.CanClaim() {
				t.Errorf("Claim() の後 = %s %s %v", q.RunningRequestID(), q.RunState(), q.UpdatedAt())
			}
		})
	}
}

func TestQueueControl_Release(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		row       queuecontrol.Record
		wantState queuecontrol.RunState
		wantErr   error
	}{
		{
			name:      "動いているときは枠を空けるだけ",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateActive, RunningRequestID: request.NewID()},
			wantState: queuecontrol.RunStateActive,
		},
		{
			name:      "止める予約なら、空けると止まる",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateStopping, RunningRequestID: request.NewID()},
			wantState: queuecontrol.RunStateStopped,
		},
		{
			name:    "枠が空なら ErrSlotEmpty",
			row:     queuecontrol.Record{RunState: queuecontrol.RunStateActive},
			wantErr: queuecontrol.ErrSlotEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q := queuecontrol.Reconstruct(tt.row)

			err := q.Release(now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Release() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if q.RunningRequestID() != "" || q.RunState() != tt.wantState || !q.UpdatedAt().Equal(now) {
				t.Errorf("Release() の後 = %q %s %v", q.RunningRequestID(), q.RunState(), q.UpdatedAt())
			}
		})
	}
}

func TestQueueControl_Pause(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	before := now.Add(-time.Hour)
	running := request.NewID()

	tests := []runStateCase{
		{
			name: "動いていて作成中があれば、止める予約にする",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateActive,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState:   queuecontrol.RunStateStopping,
			wantChanged: true,
		},
		{
			name:      "動いていて実行枠が空なら、すぐ止める",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: before},
			wantState: queuecontrol.RunStateStopped, wantChanged: true,
		},
		{
			name: "既に止める予約なら、変えない",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateStopping,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState: queuecontrol.RunStateStopping,
		},
		{
			name:      "既に止まっていれば、変えない",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
			wantState: queuecontrol.RunStateStopped,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q := queuecontrol.Reconstruct(tt.row)
			checkRunStateChange(t, q, q.Pause(now), tt, now)
		})
	}
}

func TestQueueControl_Resume(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	before := now.Add(-time.Hour)
	running := request.NewID()

	tests := []runStateCase{
		{
			name: "止める予約なら、止まる前に動いているに戻す",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateStopping,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState:   queuecontrol.RunStateActive,
			wantChanged: true,
		},
		{
			name:      "止まっていれば、動いているにする",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
			wantState: queuecontrol.RunStateActive, wantChanged: true,
		},
		{
			name: "既に動いていれば、変えない",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateActive,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState: queuecontrol.RunStateActive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q := queuecontrol.Reconstruct(tt.row)
			checkRunStateChange(t, q, q.Resume(now), tt, now)
		})
	}
}

// runStateCase は、止める・再開するの1つの場合。
type runStateCase struct {
	name        string
	row         queuecontrol.Record
	wantState   queuecontrol.RunState
	wantChanged bool
}

// checkRunStateChange は、止める・再開するの後の状態と、変えたときだけ時刻が進み、実行枠は変わらないことを確かめる。
func checkRunStateChange(t *testing.T, q *queuecontrol.QueueControl, changed bool, tt runStateCase, now time.Time) {
	t.Helper()

	wantAt := tt.row.UpdatedAt
	if tt.wantChanged {
		wantAt = now
	}

	if changed != tt.wantChanged || q.RunState() != tt.wantState || !q.UpdatedAt().Equal(wantAt) ||
		q.RunningRequestID() != tt.row.RunningRequestID {
		t.Errorf("後 = %v %s %v %q, want %v %s %v %q", changed, q.RunState(), q.UpdatedAt(), q.RunningRequestID(),
			tt.wantChanged, tt.wantState, wantAt, tt.row.RunningRequestID)
	}
}
