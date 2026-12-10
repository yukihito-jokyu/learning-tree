package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

// つなぎ直す間隔（設計書の「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」の5）。
// 切れたら5秒後につなぎ直し、続けて失敗したら間隔を2倍にして60秒までにする。
const (
	firstRetryDelay = 5 * time.Second
	maxRetryDelay   = 60 * time.Second
	retryBackoff    = 2
)

// ReconnectAgentConnectionInput は、つなぎ直す作成の AI。
type ReconnectAgentConnectionInput struct {
	Agent string
}

// AgentConnectionOutput は、1つの作成の AI とのつながりと、今のモデルの一覧（設計書の「記録を読み取る」の op=agent_models）。
// Reason はつながっていないときの理由で、ほかは空。Models はつながっていないときと読めなかったときは空。
// ModelsCause は、つないだときに一覧を読めなかった理由で、読めたときとつながっていないときは nil。画面へは出さず、ログにだけ残す。
type AgentConnectionOutput struct {
	Agent       string
	State       string
	Reason      string
	Models      []AgentModelOutput
	ModelsCause error
}

// AgentModelOutput は、作成の AI のモデルの1つ。Value は依頼の model に送る値、Name は画面に出す表示名。
type AgentModelOutput struct {
	Value string
	Name  string
}

// AgentConnectionListOutput は、作成の AI とのつながりの一覧。
type AgentConnectionListOutput struct {
	Items []AgentConnectionOutput
}

// AgentConnectionUsecase は、作成の AI とのつながりを保ち、今の状態を返す。
// 状態はメモリにだけ持つ。変わるたびに画面へ知らせ、画面は List で読み直す。
type AgentConnectionUsecase struct {
	agents   AgentClient
	notifier Notifier
	waker    QueueWaker
	after    func(d time.Duration) <-chan time.Time
	// beforeWait は、つないでいる間に、つなぎ直しの頼みを待ち始める前に呼ぶ。settled は初めのつなぎが決まると閉じる。
	// テストが「つなぎ終えてから頼みを読む」順を作るために差し替える。ふだんは何もしない。
	beforeWait func(agent agentconnection.Agent, settled <-chan struct{})

	mu        sync.Mutex
	conns     map[agentconnection.Agent]*agentconnection.AgentConnection
	reconnect map[agentconnection.Agent]chan struct{}
	// modelsCauses は、つないだときにモデルの一覧を読めなかった理由。読めたときと切れたときは消す。
	modelsCauses map[agentconnection.Agent]error
}

var (
	_ AgentModelReader = (*AgentConnectionUsecase)(nil)
	_ AgentStateReader = (*AgentConnectionUsecase)(nil)
)

// NewAgentConnectionUsecase は AgentConnectionUsecase を作る。どの作成の AI もつながっていない状態で始まる。
// waker は、つながったときに作成の処理役を起こす（待ちに入れた作成の依頼を取り出せるようになるため）。
func NewAgentConnectionUsecase(agents AgentClient, notifier Notifier, waker QueueWaker) *AgentConnectionUsecase {
	conns := agentconnection.NewAll()
	uc := &AgentConnectionUsecase{
		agents:     agents,
		notifier:   notifier,
		waker:      waker,
		after:      time.After,
		beforeWait: func(agentconnection.Agent, <-chan struct{}) {},
		conns:      make(map[agentconnection.Agent]*agentconnection.AgentConnection, len(conns)),
		reconnect:  make(map[agentconnection.Agent]chan struct{}, len(conns)),

		modelsCauses: make(map[agentconnection.Agent]error, len(conns)),
	}

	for _, c := range conns {
		uc.conns[c.Agent()] = c
		uc.reconnect[c.Agent()] = make(chan struct{}, 1)
	}

	return uc
}

// List は、作成の AI ごとの今のつながりを、画面に並べる順で返す。
func (uc *AgentConnectionUsecase) List(_ context.Context) (*AgentConnectionListOutput, error) {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	out := &AgentConnectionListOutput{Items: make([]AgentConnectionOutput, 0, len(uc.conns))}
	for _, a := range agentconnection.Agents() {
		c := uc.conns[a]

		models := []AgentModelOutput{}
		for _, m := range c.Models() {
			models = append(models, AgentModelOutput{Value: m.Value(), Name: m.Name()})
		}

		out.Items = append(out.Items, AgentConnectionOutput{
			Agent:       string(c.Agent()),
			State:       string(c.State()),
			Reason:      string(c.Reason()),
			Models:      models,
			ModelsCause: uc.modelsCauses[a],
		})
	}

	return out, nil
}

// Models は、agent の今のモデルの一覧を返す。つながっていないときと、一覧を読めなかったときは空（AgentModelReader）。
func (uc *AgentConnectionUsecase) Models(agent agentconnection.Agent) []agentconnection.Model {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	c, ok := uc.conns[agent]
	if !ok {
		return []agentconnection.Model{}
	}

	return c.Models()
}

// Connected は、agent と今つながっている（connected）かを返す（AgentStateReader）。名前が決まった作成の AI でなければ false。
func (uc *AgentConnectionUsecase) Connected(agent agentconnection.Agent) bool {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	c, ok := uc.conns[agent]

	return ok && c.State() == agentconnection.StateConnected
}

// Reconnect は、作成の AI の接続の部品を止めてから、つなぎ直す（設定の「接続し直す」）。
// つなぎ直しは Run の中で進み、ここでは待たない。前の部品を止めている間と、つなぎ直しで始めた connecting
// （初めての取り込みを含む）の間に頼まれた分は捨て、つなぎ直すのは1回にする。名前が決まった作成の AI でなければ ErrInvalidAgent を返す。
func (uc *AgentConnectionUsecase) Reconnect(_ context.Context, in ReconnectAgentConnectionInput) error {
	a, err := agentconnection.ParseAgent(in.Agent)
	if err != nil {
		return err
	}

	select {
	case uc.reconnect[a] <- struct{}{}:
	default:
		// もう頼んである
	}

	return nil
}

// Run は、作成の AI ごとにつないで、つながりを保つ。ctx が止まったら、部品を止めてから戻る。
func (uc *AgentConnectionUsecase) Run(ctx context.Context) error {
	var wg sync.WaitGroup

	for _, a := range agentconnection.Agents() {
		wg.Go(func() { uc.supervise(ctx, a) })
	}

	wg.Wait()

	return nil
}

// supervise は、1つの作成の AI のつながりを保つ。つなぎ直しを頼まれたら、今のつながりを止めて初めからつなぐ。
// つなぎ直しで始めた connecting の間に来た頼みは捨てる（取り込みを初めからやり直さない）。
func (uc *AgentConnectionUsecase) supervise(ctx context.Context, agent agentconnection.Agent) {
	reconnected := false

	for {
		keepCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		settled := make(chan struct{})

		go func() {
			defer close(done)

			uc.keep(keepCtx, agent, sync.OnceFunc(func() { close(settled) }))
		}()

		uc.beforeWait(agent, settled)
		uc.waitReconnect(ctx, agent, reconnected, settled)

		cancel()
		<-done

		if ctx.Err() != nil {
			return
		}

		// 前のつながりを止めている間に重ねて頼まれた分は、これからのつなぎ直しで果たす
		select {
		case <-uc.reconnect[agent]:
		default:
		}

		reconnected = true
	}
}

// waitReconnect は、ctx が止まるか、つなぎ直しを頼まれるまで待つ。reconnected なら、settled が閉じる
// （初めのつなぎが connected か disconnected になる）までに来た頼みは捨てる。
func (uc *AgentConnectionUsecase) waitReconnect(
	ctx context.Context,
	agent agentconnection.Agent,
	reconnected bool,
	settled <-chan struct{},
) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-uc.reconnect[agent]:
		}

		select {
		case <-settled:
			return
		default:
			if !reconnected {
				return
			}
		}
	}
}

// keep は、つないで、切れたらつなぎ直す。自動でつなぎ直さない理由で失敗したら、ctx が止まるまで待つ。
// ctx が止まったら、部品のプロセスが終わるのを待ち、理由なしで disconnected にして戻る。
// settle は、初めのつなぎが connected か disconnected になったときに呼ぶ。
func (uc *AgentConnectionUsecase) keep(ctx context.Context, agent agentconnection.Agent, settle func()) {
	delay := firstRetryDelay

	for {
		reason, connected := uc.connectOnce(ctx, agent, settle)
		if ctx.Err() != nil {
			uc.disconnect(ctx, agent, agentconnection.ReasonNone)

			return
		}

		uc.disconnect(ctx, agent, reason)

		if connected {
			delay = firstRetryDelay
		}

		if !reason.Retryable() {
			<-ctx.Done()

			return
		}

		select {
		case <-ctx.Done():
			return
		case <-uc.after(delay):
		}

		delay = min(delay*retryBackoff, maxRetryDelay)
	}
}

// connectOnce は、つないで、部品が終わるか ctx が止まるまで待つ。つながらなくなった理由（部品が終わった理由）と、一度つながったかを返す。
// ctx が止まったときは、部品のプロセスが終わるまで待ってから戻る。settle は、つなぎ終えた（つながったか、つなげなかった）ときに呼ぶ。
func (uc *AgentConnectionUsecase) connectOnce(
	ctx context.Context,
	agent agentconnection.Agent,
	settle func(),
) (agentconnection.Reason, bool) {
	uc.change(ctx, agent, (*agentconnection.AgentConnection).Start)

	exited, err := uc.agents.Connect(ctx, agent)
	if err != nil {
		settle()

		return reasonOf(err), false
	}

	if ctx.Err() == nil {
		uc.change(ctx, agent, (*agentconnection.AgentConnection).Succeed)
	}

	settle()

	if ctx.Err() == nil {
		uc.loadModels(ctx, agent)
	}

	return <-exited, true
}

// loadModels は、つながった後に一度、作成の AI のモデルの一覧を読んで、つながりと一緒に持つ（設計書の「作成のAI（Claude Code
// とCodex）とのつながりを保ち示す」の2）。読めなければ一覧を空にして理由を残し、つながりは connected のままにする。
// 読み終えたら、画面が一覧を読み直せるように connection_changed をもう一度知らせる。読んでいる間に切れていたら、何もしない。
func (uc *AgentConnectionUsecase) loadModels(ctx context.Context, agent agentconnection.Agent) {
	models, err := uc.agents.Models(ctx, agent)
	if err != nil {
		models = nil
		err = fmt.Errorf("load models: %w", err)
	}

	uc.mu.Lock()
	c := uc.conns[agent]

	loadErr := c.LoadModels(models)
	if loadErr == nil {
		uc.modelsCauses[agent] = err
	}

	state := c.State()
	uc.mu.Unlock()

	if loadErr != nil {
		return
	}

	uc.notifier.ConnectionChanged(context.WithoutCancel(ctx), string(agent), string(state))
}

// change は、つながりを fn で変え、変わったら画面へ知らせる。遷移の表にない変化は起きない順に呼ぶので、変えずに戻る。
// 止めるときの disconnected も知らせるので、ctx が止まっていても知らせる。
func (uc *AgentConnectionUsecase) change(
	ctx context.Context,
	agent agentconnection.Agent,
	fn func(c *agentconnection.AgentConnection) error,
) {
	uc.mu.Lock()
	c := uc.conns[agent]
	err := fn(c)
	state := c.State()

	if state != agentconnection.StateConnected {
		// 一覧は切れたときに空になる（domain）ので、読めなかった理由も消す
		delete(uc.modelsCauses, agent)
	}
	uc.mu.Unlock()

	if err != nil {
		return
	}

	uc.notifier.ConnectionChanged(context.WithoutCancel(ctx), string(agent), string(state))

	if state == agentconnection.StateConnected {
		uc.waker.Wake()
	}
}

func (uc *AgentConnectionUsecase) disconnect(
	ctx context.Context,
	agent agentconnection.Agent,
	reason agentconnection.Reason,
) {
	uc.change(ctx, agent, func(c *agentconnection.AgentConnection) error { return c.Disconnect(reason) })
}

// reasonOf は、つなげなかったエラーの理由を返す。理由の無いエラーは、初めのやり取りの失敗とする。
func reasonOf(err error) agentconnection.Reason {
	if ce, ok := errors.AsType[*agentconnection.ConnectError](err); ok {
		return ce.Reason
	}

	return agentconnection.ReasonHandshakeFailed
}
