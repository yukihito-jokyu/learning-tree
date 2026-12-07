package acp

import (
	"context"
	"errors"
	"fmt"
	"time"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

// modelsTimeout は、モデルの一覧を読む使い捨てのセッションの session/new の答えを待つ上限
// （設計書の「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」の15秒）。
const modelsTimeout = 15 * time.Second

// modelConfigID は、category が無い作成の AI で、モデルの項目とみなす select の項目の id。
const modelConfigID sdk.SessionConfigId = "model"

var (
	// errNoModelOption は、セッションの configOptions にモデルの項目が無いこと。
	errNoModelOption = errors.New("acp: no model config option")
	// errModelNotSelected は、session/set_config_option の答えのモデルの項目の今の値が、選んだ値と違うこと。
	errModelNotSelected = errors.New("acp: model not selected")
)

// Models は、agent の接続で使い捨てのセッションを開き（session/new だけで指示文は送らない）、答えの configOptions の
// モデルの項目の選択肢を返す（設計書の判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。
// 作業の場所はアプリのデータのフォルダ、mcpServers は空、Claude Code には settingSources を空にして渡す。
// モデルの項目が無ければ errNoModelOption を返す。
func (c *Client) Models(ctx context.Context, agent agentconnection.Agent) ([]agentconnection.Model, error) {
	lc := c.liveConn(agent)
	if lc == nil {
		return nil, errNotConnected
	}

	probeCtx, cancel := context.WithTimeout(ctx, modelsTimeout)
	defer cancel()

	sess, err := lc.conv.conn.NewSession(probeCtx, newSessionRequest(agent, c.dirs.Data, []sdk.McpServer{}))
	if err != nil {
		return nil, fmt.Errorf("session/new: %w", err)
	}

	option := modelOption(sess.ConfigOptions)
	if option == nil {
		// 一覧は空になり、理由は接続の答えに残ってログに出る（設計書の「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」）
		return nil, errNoModelOption
	}

	return modelsOf(option)
}

// modelOption は、configOptions のうちモデルの項目を返す。category が model の select の項目を先に、
// 無ければ id が model の select の項目を使う（ACP の型の注記では category は任意の値のため）。どちらも無ければ nil。
func modelOption(options []sdk.SessionConfigOption) *sdk.SessionConfigOptionSelect {
	var byID *sdk.SessionConfigOptionSelect

	for _, o := range options {
		s := o.Select
		if s == nil {
			continue
		}

		if s.Category != nil && *s.Category == sdk.SessionConfigOptionCategoryModel {
			return s
		}

		if byID == nil && s.Id == modelConfigID {
			byID = s
		}
	}

	return byID
}

// modelsOf は、モデルの項目の選択肢を、group に分かれていれば全ての group を順に並べて返す。
func modelsOf(option *sdk.SessionConfigOptionSelect) ([]agentconnection.Model, error) {
	var choices []sdk.SessionConfigSelectOption

	if option.Options.Ungrouped != nil {
		choices = append(choices, *option.Options.Ungrouped...)
	}

	if option.Options.Grouped != nil {
		for _, g := range *option.Options.Grouped {
			choices = append(choices, g.Options...)
		}
	}

	models := make([]agentconnection.Model, 0, len(choices))

	for _, ch := range choices {
		m, err := agentconnection.NewModel(string(ch.Value), ch.Name)
		if err != nil {
			return nil, fmt.Errorf("model option %q: %w", ch.Name, err)
		}

		models = append(models, m)
	}

	return models, nil
}

// selectModel は、依頼のモデル model が空でなければ、セッションの configOptions のモデルの項目を
// session/set_config_option で model に変え、答えの今の値が model になったかを確かめる。
// モデルの項目が無いか、エラーが返ったか、今の値が違えば、黙って別のモデルで作らないよう model_unavailable で失敗にする
// （設計書の「作成のAIのセッションで指示文を送る」）。部品が終わっていれば接続の切断にする。
func selectModel(
	ctx context.Context,
	lc *liveConn,
	id sdk.SessionId,
	options []sdk.SessionConfigOption,
	model string,
) error {
	if model == "" {
		return nil
	}

	option := modelOption(options)
	if option == nil {
		return modelUnavailable(lc, errNoModelOption)
	}

	resp, err := lc.conv.conn.SetSessionConfigOption(ctx, sdk.SetSessionConfigOptionRequest{
		ValueId: &sdk.SetSessionConfigOptionValueId{
			SessionId: id,
			ConfigId:  option.Id,
			Value:     sdk.SessionConfigValueId(model),
		},
	})
	if err != nil {
		return modelUnavailable(lc, fmt.Errorf("session/set_config_option: %w", err))
	}

	for _, o := range resp.ConfigOptions {
		if o.Select != nil && o.Select.Id == option.Id && string(o.Select.CurrentValue) == model {
			return nil
		}
	}

	return modelUnavailable(lc, fmt.Errorf("%w: %s", errModelNotSelected, model))
}

// modelUnavailable は、モデルに変えられなかったエラーにする。部品が終わっていれば接続の切断にする。
func modelUnavailable(lc *liveConn, err error) error {
	if lc.proc.exitError() != nil {
		return disconnected(lc)
	}

	return &agentconnection.SessionError{Failure: agentconnection.FailureModelUnavailable, Err: err}
}
