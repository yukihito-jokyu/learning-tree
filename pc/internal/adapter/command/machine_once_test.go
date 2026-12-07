package command

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var errMachine = errors.New("machine failed")

func TestOnceMachineClient_Spec(t *testing.T) {
	t.Parallel()

	m4 := &usecase.MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryBytes: 32 << 30}

	tests := []struct {
		name      string
		answers   []machineAnswer // inner が読まれた順に返す答え
		cancelAt  int             // この回目（1から）の呼び出しでは、読んでいる間に ctx を取り消す。0 なら取り消さない
		calls     int
		want      []string // 呼び出しごとの結果
		wantReads int
	}{
		{
			name:    "1回目に読めたら、2回目は読み直さず、inner が失敗する時でも同じ性能を返す",
			answers: []machineAnswer{{spec: m4}, {err: errMachine}}, calls: 2,
			want: []string{"Apple M4", "Apple M4"}, wantReads: 1,
		},
		{
			name:    "1回目に読めなければ、その失敗を覚えて返し続ける",
			answers: []machineAnswer{{err: errMachine}, {spec: m4}}, calls: 2,
			want: []string{"err", "err"}, wantReads: 1,
		},
		{
			name:    "取り消された読み取りは覚えず、次の呼び出しで読み直す",
			answers: []machineAnswer{{err: context.Canceled}, {spec: m4}}, cancelAt: 1, calls: 2,
			want: []string{"err", "Apple M4"}, wantReads: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inner := &fakeMachine{answers: tt.answers}
			c := NewOnceMachineClient(t.Context(), inner)

			got := make([]string, 0, tt.calls)
			for i := 1; i <= tt.calls; i++ {
				got = append(got, specOf(t, c, inner, i == tt.cancelAt))
			}

			if len(got) != len(tt.want) || inner.reads != tt.wantReads {
				t.Fatalf("got %q reads %d, want %q reads %d", got, inner.reads, tt.want, tt.wantReads)
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("call %d = %q, want %q", i+1, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestOnceMachineClient_Spec_closing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		closeTool bool // 終了の手順8のとおり、先に道具の受け口を閉じて道具の呼び出しの ctx を取り消す
	}{
		{name: "道具の受け口を閉じてから終了しても、終了の側は読む命令が止まるまで待つ", closeTool: true},
		{name: "道具の呼び出しが読んでいる間の終了だけで、読む命令が止まり、終了の側はそれを待つ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inner := &stoppingMachine{entered: make(chan struct{})}
			life, stopVoice := context.WithCancel(t.Context())
			c := NewOnceMachineClient(life, inner)

			toolCtx, closeTool := context.WithCancel(t.Context())
			defer closeTool()

			toolDone := make(chan error, 1)

			go func() {
				_, err := c.Spec(toolCtx)
				toolDone <- err
			}()

			<-inner.entered

			probeDone := make(chan bool, 1)

			go func() {
				//nolint:errcheck // 終了で取り消された誤りを返すだけで、戻った時に命令が止まっていたかを見る
				_, _ = c.Spec(life)

				probeDone <- inner.finished.Load()
			}()

			if tt.closeTool {
				closeTool()
			}

			stopVoice()

			select {
			case finished := <-probeDone:
				if !finished {
					t.Error("終了の側が、読む命令の止まる前に戻った")
				}

			case <-time.After(5 * time.Second):
				t.Fatal("終了しても、読む命令が止まらない")
			}

			if err := <-toolDone; err == nil {
				t.Error("道具の呼び出しが、止めた読み取りの結果を返した")
			}
		})
	}
}

// specOf は、Spec を呼んで中央処理装置の名前か "err" を返す。cancel なら、inner が読んでいる間に ctx を取り消す
// （アプリの終了で、読む命令が止まった場合）。
func specOf(t *testing.T, c *OnceMachineClient, inner *fakeMachine, cancel bool) string {
	t.Helper()

	ctx, stop := context.WithCancel(t.Context())
	defer stop()

	inner.stop = nil
	if cancel {
		inner.stop = stop
	}

	s, err := c.Spec(ctx)
	if err != nil {
		return "err"
	}

	return s.CPU
}

type machineAnswer struct {
	spec *usecase.MachineSpec
	err  error
}

// fakeMachine は、読まれた順に決めた答えを返し、読まれた回数を reads に残す。stop があれば、答える前に呼ぶ。
type fakeMachine struct {
	answers []machineAnswer
	reads   int
	stop    context.CancelFunc
}

func (m *fakeMachine) Spec(context.Context) (*usecase.MachineSpec, error) {
	a := m.answers[m.reads]
	m.reads++

	if m.stop != nil {
		m.stop()
	}

	if a.err != nil {
		return nil, a.err
	}

	return a.spec, nil
}

// stoppingMachine は、ctx が取り消されるまで読み、取り消されたら 100ms かけて止まる（命令が止まって Wait が戻るまでの代わり）。
// 止まり終えたら finished を立てる。初めに読み始めたときに entered を閉じる。
type stoppingMachine struct {
	entered  chan struct{}
	once     sync.Once
	finished atomic.Bool
}

func (m *stoppingMachine) Spec(ctx context.Context) (*usecase.MachineSpec, error) {
	m.once.Do(func() { close(m.entered) })

	<-ctx.Done()
	time.Sleep(100 * time.Millisecond)
	m.finished.Store(true)

	return nil, fmt.Errorf("read machine spec: %w", ctx.Err())
}
