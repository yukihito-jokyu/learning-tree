package command

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.MachineClient = (*OnceMachineClient)(nil)

// OnceMachineClient は、PC の性能を1回だけ読み、その結果を覚えて返す（設計書の判断「PCアプリは起動のときにPCの性能を調べ、
// エンジンを勧める」）。声の画面と声の道具に同じものを渡し、勧めるエンジンを食い違わせない。
// 読めなかった結果も覚える。ただし取り消されて止まった読み取りは覚えず、次の呼び出しで読み直す。
type OnceMachineClient struct {
	// closing はアプリの終了で閉じる。どの呼び手が読み始めても、終了で読む命令を止める
	closing <-chan struct{}
	inner   usecase.MachineClient
	// turn は、読み取りを1本にする順番の札。ctx の取り消しで待つのをやめられるよう、Mutex ではなく大きさ1の通り道にする
	turn chan struct{}
	read bool
	spec *usecase.MachineSpec
	err  error
}

// NewOnceMachineClient は OnceMachineClient を作る。life はアプリの終了で取り消される ctx、inner は性能を読む部品。
func NewOnceMachineClient(life context.Context, inner usecase.MachineClient) *OnceMachineClient {
	return &OnceMachineClient{closing: life.Done(), inner: inner, turn: make(chan struct{}, 1)}
}

// Spec は、覚えた結果があればそれを返し、無ければ inner に読ませる。読む命令は、呼び手の ctx とアプリの終了の
// どちらの取り消しでも止まる。アプリの終了で待つのをやめるときは、ほかの呼び手の読む命令が止まるまで待ってから返す
// （VoiceUsecase の readSpec が、命令を残してプロセスを終えないため）。
func (c *OnceMachineClient) Spec(ctx context.Context) (*usecase.MachineSpec, error) {
	select {
	case c.turn <- struct{}{}:
	case <-ctx.Done():
		// 終了のときは、読んでいる呼び手が札を返す（読む命令が止まる）まで待つ
		if c.closed() {
			c.turn <- struct{}{}

			<-c.turn
		}

		return nil, fmt.Errorf("wait machine spec: %w", ctx.Err())
	}

	defer func() { <-c.turn }()

	if !c.read {
		spec, err := c.readInner(ctx)
		if err != nil && (ctx.Err() != nil || c.closed()) {
			return nil, err
		}

		c.read, c.spec, c.err = true, spec, err
	}

	if c.err != nil {
		return nil, c.err
	}

	copied := *c.spec

	return &copied, nil
}

// readInner は、呼び手の ctx から作った子の ctx で inner に読ませ、アプリの終了でもその子を取り消す。
func (c *OnceMachineClient) readInner(ctx context.Context) (*usecase.MachineSpec, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		select {
		case <-c.closing:
			cancel()
		case <-ctx.Done():
		}
	}()

	return c.inner.Spec(ctx)
}

// closed は、アプリの終了が始まったかを返す。
func (c *OnceMachineClient) closed() bool {
	select {
	case <-c.closing:
		return true
	default:
		return false
	}
}
