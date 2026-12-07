// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
)

// registrationFixture は、登録中の a と失敗の b を足した記録。
type registrationFixture struct {
	repo *VoiceRegistrationRepository
	a    *voiceregistration.VoiceRegistration
	b    *voiceregistration.VoiceRegistration
}

var registrationBase = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

func TestVoiceRegistrationRepository(t *testing.T) {
	t.Parallel()

	later := registrationBase.Add(time.Minute)

	tests := []struct {
		name        string
		op          func(ctx context.Context, f registrationFixture) error
		wantA       voiceregistration.State // 空なら a の行が無い
		wantReason  string
		wantErr     error
		wantPending int
	}{
		{
			name:        "足した行を名前で読め、登録中の行だけを数える",
			op:          func(context.Context, registrationFixture) error { return nil },
			wantA:       voiceregistration.StateRegistering,
			wantPending: 1,
		},
		{
			name: "登録中の行を登録済みにする",
			op: func(ctx context.Context, f registrationFixture) error {
				return errors.Join(f.a.Complete(later), f.repo.Update(ctx, f.a))
			},
			wantA: voiceregistration.StateRegistered,
		},
		{
			name: "登録中の行を、理由を付けて失敗にする",
			op: func(ctx context.Context, f registrationFixture) error {
				return errors.Join(f.a.Fail("engine not installed", later), f.repo.Update(ctx, f.a))
			},
			wantA:      voiceregistration.StateFailed,
			wantReason: "engine not installed",
		},
		{
			name: "登録中でない行は書き換えない",
			op: func(ctx context.Context, f registrationFixture) error {
				return f.repo.Update(ctx, voiceregistration.Reconstruct(voiceregistration.Record{
					ID: f.b.ID(), State: voiceregistration.StateRegistered, UpdatedAt: later,
				}))
			},
			wantA:       voiceregistration.StateRegistering,
			wantErr:     voiceregistration.ErrNotFound,
			wantPending: 1,
		},
		{
			name: "行を消す",
			op:   func(ctx context.Context, f registrationFixture) error { return f.repo.Delete(ctx, f.a.ID()) },
		},
		{
			name: "無い行は消せない",
			op: func(ctx context.Context, f registrationFixture) error {
				return f.repo.Delete(ctx, voiceregistration.NewID())
			},
			wantA:       voiceregistration.StateRegistering,
			wantErr:     voiceregistration.ErrNotFound,
			wantPending: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newRegistrationFixture(t)

			if err := tt.op(t.Context(), f); !errors.Is(err, tt.wantErr) {
				t.Fatalf("op error = %v, want %v", err, tt.wantErr)
			}

			checkRegistrationRow(t, f, tt.wantA, tt.wantReason)

			pending, err := f.repo.ListRegistering(t.Context())
			if err != nil || len(pending) != tt.wantPending {
				t.Errorf("ListRegistering() = %d rows, %v, want %d", len(pending), err, tt.wantPending)
			}
		})
	}
}

// newRegistrationFixture は、移行した記録に、登録中の a と失敗の b を足す。
func newRegistrationFixture(t *testing.T) registrationFixture {
	t.Helper()

	db := openDB(t, 0)
	migrateApp(t, db)

	f := registrationFixture{
		repo: NewVoiceRegistrationRepository(db),
		a:    newRegistration(t, "a", registrationBase),
		b:    newRegistration(t, "b", registrationBase.Add(time.Second)),
	}

	if err := f.b.Fail("PCアプリが止まったため中断した", registrationBase); err != nil {
		t.Fatal(err)
	}

	for _, v := range []*voiceregistration.VoiceRegistration{f.a, f.b} {
		if err := f.repo.Create(t.Context(), v); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	return f
}

// newRegistration は、録音10秒の VoxCPM2 の登録中の行を作る。
func newRegistration(t *testing.T, name string, now time.Time) *voiceregistration.VoiceRegistration {
	t.Helper()

	sub, err := voiceregistration.NewSubmission(name, "こんにちは。", true)
	if err != nil {
		t.Fatal(err)
	}

	r, err := voiceregistration.New(sub, voice.EngineVoxCPM2, 10.08, now)
	if err != nil {
		t.Fatal(err)
	}

	return r
}

// checkRegistrationRow は、読み直した a の行が、足した値と、期待する状態・理由を持つことを確かめる。state が空なら行が無いこと。
func checkRegistrationRow(t *testing.T, f registrationFixture, state voiceregistration.State, reason string) {
	t.Helper()

	got, err := f.repo.FindByName(t.Context(), "a")
	if state == "" {
		if !errors.Is(err, voiceregistration.ErrNotFound) {
			t.Errorf("FindByName() error = %v, want ErrNotFound", err)
		}

		return
	}

	if err != nil {
		t.Fatalf("FindByName() error = %v", err)
	}

	a := f.a
	if got.ID() != a.ID() || got.Name() != a.Name() || got.Engine() != a.Engine() ||
		got.RecordingSeconds() != a.RecordingSeconds() || got.Transcript() != a.Transcript() ||
		got.ConsentText() != voiceregistration.ConsentText || !got.ConsentedAt().Equal(a.ConsentedAt()) ||
		!got.CreatedAt().Equal(a.CreatedAt()) {
		t.Errorf("FindByName() = %+v, want %+v", got, a)
	}

	if got.State() != state || got.Reason() != reason {
		t.Errorf("state, reason = %s %q, want %s %q", got.State(), got.Reason(), state, reason)
	}
}
