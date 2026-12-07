package command

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.MachineClient = (*OnceMachineClient)(nil)

// OnceMachineClient は、PC の性能を1回だけ読み、その結果を覚えて返す（設計書の判断「PCアプリは起動のときにPCの性能を調べ、
// エンジンを勧める」）。声の画面と声の道具に同じものを渡し、勧めるエンジンを食い違わせない。
// 読めなかった結果も覚える。ただし呼んだ側の ctx が取り消されて止まった読み取りは覚えず、次の呼び出しで読み直す。
type OnceMachineClient struct {
	inner usecase.MachineClient
	// turn は、読み取りを1本にする順番の札。ctx の取り消しで待つのをやめられるよう、Mutex ではなく大きさ1の通り道にする
	turn chan struct{}
	read bool
	spec *usecase.MachineSpec
	err  error
}

// NewOnceMachineClient は OnceMachineClient を作る。inner は性能を読む部品。
func NewOnceMachineClient(inner usecase.MachineClient) *OnceMachineClient {
	return &OnceMachineClient{inner: inner, turn: make(chan struct{}, 1)}
}

// Spec は、覚えた結果があればそれを返し、無ければ ctx の下で inner に読ませる。ctx の取り消しは読む命令に届く。
func (c *OnceMachineClient) Spec(ctx context.Context) (*usecase.MachineSpec, error) {
	select {
	case c.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, fmt.Errorf("wait machine spec: %w", ctx.Err())
	}

	defer func() { <-c.turn }()

	if !c.read {
		spec, err := c.inner.Spec(ctx)
		if err != nil && ctx.Err() != nil {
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
