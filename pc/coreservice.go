package main

import (
	"context"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"learningtree/pc/internal/core"
)

// CoreService は画面から呼ぶ中核の窓口（Wails の結び付けた関数）。
// 中核は二重起動の判定（application.New）の後、このサービスの起動で用意する（F021）。
// 先に用意すると、2 つ目の起動が取り次ぎ役につないで 1 つ目の接続を押し出してしまう。
type CoreService struct{ c *core.Core }

func (s *CoreService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	c, err := core.Start(ctx, func(st core.Status) { application.Get().Event.Emit("status", st) })
	if err != nil {
		return err
	}
	s.c = c
	return nil
}

func (s *CoreService) ServiceShutdown() error {
	if s.c != nil {
		s.c.Close()
	}
	return nil
}

// Status は中核の今の状態を返す。
func (s *CoreService) Status() core.Status {
	s.c.Log.Debug("status requested by the screen")
	return s.c.Status()
}

// SelfTest は画面の自己試験の名前（環境変数 LT_SELFTEST）を返す。空なら試験をしない（基盤の検証用）。
func (s *CoreService) SelfTest() string { return os.Getenv("LT_SELFTEST") }

// Report は画面の自己試験の結果をログに残す（基盤の検証用）。
func (s *CoreService) Report(name, result string) {
	s.c.Log.Info("selftest", "name", name, "result", result)
}

// PairingCode は画面に出す、スマホをつなぐコード（IF027）。
type PairingCode struct {
	Code      string `json:"code"`
	ExpiresAt int64  `json:"expiresAt"`
	Error     string `json:"error"`
}

// IssuePairingCode はスマホをつなぐ 6 けたのコードを作る。
func (s *CoreService) IssuePairingCode(ctx context.Context) PairingCode {
	c, err := s.c.IssuePairingCode(ctx)
	switch {
	case err != nil:
		return PairingCode{Error: err.Error()}
	case c.Code == "":
		return PairingCode{Error: c.Limit}
	}
	return PairingCode{Code: c.Code, ExpiresAt: c.ExpiresAt}
}
