package agentconnection_test

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestRespondPermission(t *testing.T) {
	t.Parallel()

	const folder = "/work/project/videos/v1"

	tests := []struct {
		name  string
		input agentconnection.PermissionRequest
		want  agentconnection.PermissionResponse
	}{
		{
			name: "出力先のフォルダの中への書き込みは許す",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{folder + "/deck/scene1.md"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Allowed: true},
		},
		{
			name: "出力先のフォルダそのものの読み取りと検索は許す",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindSearch, Paths: []string{folder, folder + "/a"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Allowed: true},
		},
		{
			name: "読み取りも中なら許す",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindRead, Paths: []string{folder + "/script.md"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Allowed: true},
		},
		{
			name: "プロジェクトのフォルダ（作業の場所）でも出力先の外なら断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{"/work/project/notes.md"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダの外: /work/project/notes.md"},
		},
		{
			name: "名前が出力先のフォルダで始まる隣のフォルダは外として断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{folder + "x/a.md"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダの外: " + folder + "x/a.md"},
		},
		{
			name: "1つでも外のパスがあれば断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{folder + "/a", "/etc/hosts"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダの外: /etc/hosts"},
		},
		{
			name: "相対パスは外として断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{"deck/a.md"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダの外: deck/a.md"},
		},
		{
			name: "パスを解けなかった（空）は外として断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{""}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダの外: "},
		},
		{
			name:  "書き込みに対象のパスが無ければ断る",
			input: agentconnection.PermissionRequest{Kind: agentconnection.ToolKindEdit, Folder: folder},
			want:  agentconnection.PermissionResponse{Reason: "対象のパスが無い"},
		},
		{
			name: "出力先のフォルダが決まっていなければ断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindEdit, Paths: []string{folder + "/a"},
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダが決まっていない"},
		},
		{
			name: "Claude Code のアプリの道具の呼出し（kind=other）は許す",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindOther, ToolName: "mcp__learning-tree__deck_run", Folder: folder,
			},
			want: agentconnection.PermissionResponse{Allowed: true},
		},
		{
			name: "Codex のアプリの道具の呼出し（kind=execute、名前は直前の知らせ）は許す",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindExecute, ToolName: "mcp.learning-tree.voice_speak", Folder: folder,
			},
			want: agentconnection.PermissionResponse{Allowed: true},
		},
		{
			name: "命令の文があれば、名前がアプリの道具に見えても断る",
			input: agentconnection.PermissionRequest{
				Kind:     agentconnection.ToolKindExecute,
				ToolName: "mcp.learning-tree.deck_run",
				Command:  "mcp.learning-tree.deck_run",
				Folder:   folder,
			},
			want: agentconnection.PermissionResponse{Reason: "命令の実行は許さない"},
		},
		{
			name: "ほかのサーバーの道具は断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindOther, ToolName: "mcp__node_repl__run", Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "この種類の操作は許さない"},
		},
		{
			name: "アプリの道具の名前に後ろから文を足したものは断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindOther, ToolName: "mcp__learning-tree__deck_run; rm -rf /", Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "この種類の操作は許さない"},
		},
		{
			name: "motion-deck の命令の実行は、出力先のフォルダの中でも断る",
			input: agentconnection.PermissionRequest{
				Kind:    agentconnection.ToolKindExecute,
				Command: "motion-deck render deck",
				Paths:   []string{folder},
				Folder:  folder,
			},
			want: agentconnection.PermissionResponse{Reason: "命令の実行は許さない"},
		},
		{
			name: "出力先のフォルダの中だけを書き換える sed -i '' の命令は許す",
			input: agentconnection.PermissionRequest{
				Kind:    agentconnection.ToolKindExecute,
				Command: "sed -i '' 's/a/b/g' " + folder + "/index.html",
				Paths:   []string{folder + "/index.html"},
				Folder:  folder,
			},
			want: agentconnection.PermissionResponse{Allowed: true},
		},
		{
			name: "sed -i '' の命令でも、書き換える先（リンクを解いた実体）が外なら断る",
			input: agentconnection.PermissionRequest{
				Kind:    agentconnection.ToolKindExecute,
				Command: "sed -i '' 's/a/b/g' " + folder + "/link/index.html",
				Paths:   []string{"/work/outside/index.html"},
				Folder:  folder,
			},
			want: agentconnection.PermissionResponse{Reason: "出力先のフォルダの外: /work/outside/index.html"},
		},
		{
			name: "sed -i '' の命令でも、書き換える先が渡されなければ断る",
			input: agentconnection.PermissionRequest{
				Kind:    agentconnection.ToolKindExecute,
				Command: "sed -i '' 's/a/b/g' " + folder + "/index.html",
				Folder:  folder,
			},
			want: agentconnection.PermissionResponse{Reason: "対象のパスが無い"},
		},
		{
			name: "python3 の命令は、出力先のフォルダの中でも断る",
			input: agentconnection.PermissionRequest{
				Kind:    agentconnection.ToolKindExecute,
				Command: "python3 -I - <<'EOF'\nopen('index.html','w')\nEOF",
				Paths:   []string{folder},
				Folder:  folder,
			},
			want: agentconnection.PermissionResponse{Reason: "命令の実行は許さない"},
		},
		{
			name: "命令の文の無い実行も断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindExecute, Paths: []string{folder}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "この種類の操作は許さない"},
		},
		{
			name: "削除は出力先のフォルダの中でも断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindDelete, Paths: []string{folder + "/a"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "この種類の操作は許さない"},
		},
		{
			name: "外からの取得は断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindFetch, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "この種類の操作は許さない"},
		},
		{
			name: "モードの切り替えは断る",
			input: agentconnection.PermissionRequest{
				Kind: agentconnection.ToolKindSwitchMode, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "この種類の操作は許さない"},
		},
		{
			name: "操作の種類が無ければ、アプリの道具の名前でも断る",
			input: agentconnection.PermissionRequest{
				ToolName: "mcp__learning-tree__deck_run", Paths: []string{folder + "/a"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "操作の種類が無いか分からない"},
		},
		{
			name: "仕様に無い操作の種類は断る",
			input: agentconnection.PermissionRequest{
				Kind: "write", Paths: []string{folder + "/a"}, Folder: folder,
			},
			want: agentconnection.PermissionResponse{Reason: "操作の種類が無いか分からない"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := agentconnection.RespondPermission(tt.input)
			if got != tt.want {
				t.Errorf("RespondPermission() = %+v, want %+v", got, tt.want)
			}

			// 同じ要求には同じ答えを返す
			if again := agentconnection.RespondPermission(tt.input); again != got {
				t.Errorf("2回目の RespondPermission() = %+v, want %+v", again, got)
			}
		})
	}
}
