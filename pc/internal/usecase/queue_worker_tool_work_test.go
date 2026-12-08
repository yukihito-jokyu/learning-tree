package usecase

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// 元の動画の作成で上限に当たって待ちに戻すときも、作成の AI が始めた声の作業を止めて止まりきるのを待ってから、
// 作りかけのフォルダを消す（消した後に、止める前の作業が書き戻さないように）。
func TestQueueWorker_drain_postponedWaitsToolWork(t *testing.T) {
	t.Parallel()

	run, _ := newWorkerRun(t, request.AgentClaudeCode)
	run.agents.err = &agentconnection.SessionError{Failure: agentconnection.FailureUsageLimited}

	probe := &toolWorkProbe{}
	prompted := false
	run.agents.onPrompt = func() {
		prompted = true

		probe.start(t, run)
	}
	// 作る前に消す1回目は見ない。作成の AI に送った後に消した時点だけを見る
	run.folders.removeAllHook = func() {
		if prompted {
			probe.record()
		}
	}

	run.w.drain(t.Context())

	if got := probe.seen(); !slices.Equal(got, []bool{true}) {
		t.Errorf("作りかけのフォルダを消したときに作業が止まりきっていたか = %v, want [true]", got)
	}

	if s := run.requests.requests[0].State(); s != request.StateWaiting {
		t.Errorf("依頼の状態 = %s, want 待ちに戻す", s)
	}
}

// toolWorkProbe は、作成の AI がアプリの道具で中核の作業を始めた様子を作り、ある時点でその作業が止まりきっていたかを残す。
// 作業はセッションが終わると止まり始め、20ms 後に止まりきる。
type toolWorkProbe struct {
	mu      sync.Mutex
	ended   bool
	records []bool
}

// start は、作成中のセッションで作業を1つ始める。作成の AI に送っている間（onPrompt）に呼ぶ。
func (p *toolWorkProbe) start(t *testing.T, run *workerRun) {
	t.Helper()

	sess := run.w.AppToolSession()
	if sess.Work == nil || !sess.Work.Start() {
		t.Error("作成中のセッションで作業を始められない")

		return
	}

	go func() {
		defer sess.Work.End()

		<-sess.Done
		time.Sleep(20 * time.Millisecond)

		p.mu.Lock()
		p.ended = true
		p.mu.Unlock()
	}()
}

// record は、呼んだ時点で作業が止まりきっていたかを残す。
func (p *toolWorkProbe) record() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.records = append(p.records, p.ended)
}

// seen は、record で残したものを返す。
func (p *toolWorkProbe) seen() []bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	return slices.Clone(p.records)
}
