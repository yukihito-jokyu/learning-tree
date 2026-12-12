package wrangler

import (
	"errors"
	"testing"
)

func TestClient_HasSecret(t *testing.T) {
	t.Parallel()

	// wrangler 4.158.0 の secret list --format json の形（名前と種類だけ）
	const list = `[\n  {\n    "name": "FCM_SERVICE_ACCOUNT",\n    "type": "secret_text"\n  },\n` +
		`  {\n    "name": "PC_ID",\n    "type": "secret_text"\n  }\n]\n`

	tests := []struct {
		name    string
		env     []string
		want    bool
		wantErr error
	}{
		{name: "名前の一覧にあれば true", env: []string{"FAKE_SECRET_OUT=" + list}, want: true},
		{
			name: "一覧の前に注意の行があっても読む",
			env:  []string{"FAKE_SECRET_OUT=▲ [WARNING] something\\n" + list},
			want: true,
		},
		{
			name: "名前の一覧に無ければ false",
			env:  []string{`FAKE_SECRET_OUT=[\n  {\n    "name": "PC_ID",\n    "type": "secret_text"\n  }\n]\n`},
		},
		{name: "秘密の値が1つも無ければ false", env: []string{`FAKE_SECRET_OUT=[]\n`}},
		{
			name: "Worker がまだ無ければ false（初めての配備）",
			env: []string{
				"FAKE_SECRET_EXIT=1",
				`FAKE_SECRET_OUT=\n✘ [ERROR] Worker "learning-tree-relay" not found.\n\nIf this is a new Worker, run ` +
					"`wrangler deploy`" + ` first to create it.\n`,
			},
		},
		{
			name:    "ほかの理由で止まれば、あるか無いかを決めずに誤りを返す",
			env:     []string{"FAKE_SECRET_EXIT=1", "FAKE_SECRET_OUT=" + coloredError},
			wantErr: errWranglerFailed,
		},
		{
			name:    "一覧が読めなければ誤りを返す",
			env:     []string{`FAKE_SECRET_OUT=not json\n`},
			wantErr: errSecretList,
		},
		{
			name:    "一覧の JSON が壊れていれば誤りを返す",
			env:     []string{`FAKE_SECRET_OUT=[{"name":\n`},
			wantErr: errSecretList,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, log := newFakeClient(t, tt.env, nil)

			got, err := c.HasSecret(t.Context(), "FCM_SERVICE_ACCOUNT")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}

			checkLog(t, readLog(t, log), []string{`^wrangler secret list --name learning-tree-relay --format json$`})
		})
	}
}
