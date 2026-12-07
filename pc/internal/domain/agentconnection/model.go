package agentconnection

// Model は、作成の AI がセッションの configOptions のモデルの項目で示す選択肢の1つ（設計書の判断
// 「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。値は requests.model にそのまま入れ、表示名は画面に出す。
type Model struct {
	value string
	name  string
}

// NewModel は、選択肢の値と表示名からモデルを作る。値が空なら ErrInvalidModel を返す。
// 表示名が空なら値を表示名にする（画面は表示名が無ければ値をそのまま示す）。
func NewModel(value, name string) (Model, error) {
	if value == "" {
		return Model{}, ErrInvalidModel
	}

	if name == "" {
		name = value
	}

	return Model{value: value, name: name}, nil
}

// Value は選択肢の値を返す。
func (m Model) Value() string { return m.value }

// Name は表示名を返す。
func (m Model) Name() string { return m.name }

// LoadModels は、つないだときに読んだモデルの一覧を持つ。つながっていなければ ErrInvalidTransition を返し、持たない
// （読んでいる間に切れたら、一覧は空のままにする）。読めなかったときは空の一覧を渡す。
func (c *AgentConnection) LoadModels(models []Model) error {
	if c.state != StateConnected {
		return ErrInvalidTransition
	}

	c.models = append([]Model{}, models...)

	return nil
}

// Models は、今のモデルの一覧を返す。つながっていないときと、一覧を読めなかったときは空。
func (c *AgentConnection) Models() []Model {
	return append([]Model{}, c.models...)
}
