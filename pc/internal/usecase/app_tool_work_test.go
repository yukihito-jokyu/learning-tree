package usecase

import (
	"testing"
	"time"
)

func TestAppToolWork(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// running は、Close の前に始めて、まだ止まりきっていない作業の数
		running int
	}{
		{name: "作業が無ければ Close はすぐ戻り、その後は始められない", running: 0},
		{name: "続いている作業があれば、すべて止まりきるまで Close は戻らない", running: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := &AppToolWork{}
			ended := make(chan struct{}, tt.running)

			for range tt.running {
				if !w.Start() {
					t.Fatal("Start() = false, want 締め切る前は true")
				}

				go func() {
					time.Sleep(10 * time.Millisecond)

					ended <- struct{}{}

					w.End()
				}()
			}

			w.Close()

			if len(ended) != tt.running {
				t.Errorf("Close の後に止まりきった作業 = %d, want %d", len(ended), tt.running)
			}

			if w.Start() {
				t.Error("Start() = true, want 締め切った後は false")
			}
		})
	}
}
