package agentconnection_test

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestEditTargets(t *testing.T) {
	t.Parallel()

	const out = "/work/p1/videos/v1"

	tests := []struct {
		name    string
		command string
		want    []string // nil は形に合わない
	}{
		// 許す形
		{
			name: "#299 で断られた形を絶対パスにしたもの（-e を重ね、&& でつなぎ、grep | head で確かめる）",
			command: "sed -i '' -e 's/ data-stagger=\"6\"//g' " +
				"-e 's/width=\"96\" height=\"104\"/width=\"140\" height=\"152\"/g' " +
				out + "/index.html && sed -i '' -e 's/margin-top: 70px/margin-top: 120px/' " + out + "/theme.css && " +
				"grep -n 'stagger\\|140' " + out + "/index.html | head",
			want: []string{out + "/index.html", out + "/theme.css"},
		},
		{
			name:    "cd の後の相対パスは cd の先から",
			command: "cd " + out + " && sed -i '' 's/a/b/g' index.html deck/theme.css",
			want:    []string{out, out + "/index.html", out + "/deck/theme.css"},
		},
		{name: "-E と、-e の無い1つの式", command: "sed -i '' -E 's|a+|b|2' " + out + "/a.md", want: []string{out + "/a.md"}},
		{
			name:    "; でつないだ s の置き換え",
			command: "sed -i '' 's/a/b/; s#c#d#gI' " + out + "/a.md",
			want:    []string{out + "/a.md"},
		},
		{
			name:    "式の中の \\ で区切りの文字を文字にする",
			command: `sed -i '' 's/a\/b/c/' ` + out + "/a.md",
			want:    []string{out + "/a.md"},
		},
		{name: "日本語のファイル名と式", command: "sed -i '' 's/りんご/みかん/' " + out + "/台本.md", want: []string{out + "/台本.md"}},
		{name: "二重引用符の中の展開の無い文字", command: `sed -i '' "s/a/b/" "` + out + `/a b.md"`, want: []string{out + "/a b.md"}},

		// 形に合わない（出力先の外へ書きうる、または判定できない）
		{
			name:    "#299 で断られた形のまま（cd の無い相対パス）",
			command: "sed -i '' -e 's/a/b/' index.html && grep -n a index.html | head",
			want:    nil,
		},
		{name: "python3 の命令", command: "python3 -I - <<'EOF'\nopen('/etc/x','w')\nEOF", want: nil},
		{name: "python3 -c", command: `python3 -c "open('x','w')"`, want: nil},
		{name: "-i の後ろに '' が無い（macOS の sed では式が控えの名前になる）", command: "sed -i 's/a/b/' " + out + "/a.md", want: nil},
		{name: "-i'' は -i と同じ語になる", command: "sed -i'' 's/a/b/' " + out + "/a.md", want: nil},
		{name: "-i.bak の控え", command: "sed -i.bak 's/a/b/' " + out + "/a.md", want: nil},
		{name: "-i の無い sed", command: "sed 's/a/b/' " + out + "/a.md", want: nil},
		{name: "-f で式のファイルを読む", command: "sed -i '' -f x.sed " + out + "/a.md", want: nil},
		{name: "-n などほかの印", command: "sed -i '' -n 's/a/b/p' " + out + "/a.md", want: nil},
		{name: "ファイルの無い sed", command: "sed -i '' 's/a/b/'", want: nil},
		{name: "- で始まるファイル", command: "sed -i '' 's/a/b/' -- " + out + "/a.md", want: nil},
		{name: "s の w の印（ファイルへ書く）", command: "sed -i '' 's/a/b/w /tmp/x' " + out + "/a.md", want: nil},
		{name: "s の e の印（命令を実行する）", command: "sed -i '' 's/a/b/e' " + out + "/a.md", want: nil},
		{name: "w の命令", command: "sed -i '' 's/a/b/;w /tmp/x' " + out + "/a.md", want: nil},
		{name: "r の命令", command: "sed -i '' 'r /etc/passwd' " + out + "/a.md", want: nil},
		{name: "e の命令", command: "sed -i '' 'e touch /tmp/x' " + out + "/a.md", want: nil},
		{
			name:    "型の [...] の中の区切りで読みをずらし、w の印を隠す（macOS の sed）",
			command: "cd " + out + " && sed -i '' 's/[/]/g;s|a/w /tmp/evil|b|' index.html",
			want:    nil,
		},
		{
			name:    "型の [...] の中の区切りで読みをずらし、e の印を隠す（GNU sed）",
			command: "sed -i '' -e 's/[/]*$/;s:x/e;#:y:' " + out + "/f",
			want:    nil,
		},
		{name: "型の [ は断る", command: "sed -i '' 's/[ab]/c/' " + out + "/a.md", want: nil},
		{name: "置き換えの側の [ は許す", command: "sed -i '' 's/a/[b]/' " + out + "/a.md", want: []string{out + "/a.md"}},
		{name: "zsh の =名前 の展開", command: "cd " + out + " && sed -i '' s/a/b/ =victim", want: nil},
		{name: "ASCII の外の区切り", command: "sed -i '' 'sあaあbあ' " + out + "/a.md", want: nil},
		{name: "番地付きの式", command: "sed -i '' '1s/a/b/' " + out + "/a.md", want: nil},
		{name: "閉じていない s", command: "sed -i '' 's/a/b' " + out + "/a.md", want: nil},
		{name: "英字の区切り", command: "sed -i '' 'sxaxbx' " + out + "/a.md", want: nil},
		{name: ".. を含むパス", command: "sed -i '' 's/a/b/' " + out + "/../v2/a.md", want: nil},
		{name: "cd の先に ..", command: "cd " + out + "/.. && sed -i '' 's/a/b/' a.md", want: nil},
		{name: "cd の先が相対パス", command: "cd videos/v1 && sed -i '' 's/a/b/' a.md", want: nil},
		{name: "引数の無い cd", command: "cd && sed -i '' 's/a/b/' a.md", want: nil},
		{name: "~ の展開", command: "sed -i '' 's/a/b/' ~/a.md", want: nil},
		{name: "変数の展開", command: "sed -i '' 's/a/b/' $HOME/a.md", want: nil},
		{name: "二重引用符の中の変数", command: `sed -i '' 's/a/b/' "$HOME/a.md"`, want: nil},
		{name: "命令の置換", command: "sed -i '' 's/a/b/' `pwd`/a.md", want: nil},
		{name: "ワイルドカード", command: "sed -i '' 's/a/b/' " + out + "/*.md", want: nil},
		{name: "リダイレクト", command: "sed -i '' 's/a/b/' " + out + "/a.md > /tmp/x", want: nil},
		{name: "; でつないだほかの命令", command: "sed -i '' 's/a/b/' " + out + "/a.md; rm -rf /", want: nil},
		{name: "|| でつないだ命令", command: "sed -i '' 's/a/b/' " + out + "/a.md || touch /tmp/x", want: nil},
		{name: "空白の無い &&", command: "sed -i '' 's/a/b/' " + out + "/a.md&&ls", want: nil},
		{name: "後ろに置いた &", command: "sed -i '' 's/a/b/' " + out + "/a.md &", want: nil},
		{name: "引用符の外の改行", command: "sed -i '' 's/a/b/' " + out + "/a.md\ntouch /tmp/x", want: nil},
		{name: "閉じていない引用符", command: "sed -i '' 's/a/b/ " + out + "/a.md", want: nil},
		{name: "読むだけでない命令をつなぐ", command: "sed -i '' 's/a/b/' " + out + "/a.md && rm " + out + "/a.md", want: nil},
		{
			name:    "| の先が読むだけでない",
			command: "sed -i '' 's/a/b/' " + out + "/a.md && cat " + out + "/a.md | tee /tmp/x",
			want:    nil,
		},
		{name: "sed を | の中に置く", command: "cat a | sed -i '' 's/a/b/' " + out + "/a.md", want: nil},
		{name: "読むだけの命令だけ（書き換えが無い）", command: "grep -n a " + out + "/a.md | head", want: nil},
		{name: "motion-deck の命令", command: "motion-deck render", want: nil},
		{name: "前に環境変数を置く", command: "LANG=C sed -i '' 's/a/b/' " + out + "/a.md", want: nil},
		{name: "Codex の配列の命令（JSON の文のまま）", command: `["bash","-lc","sed -i '' 's/a/b/' /w/a.md"]`, want: nil},
		{name: "空の命令", command: "", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := agentconnection.EditTargets(tt.command)
			if tt.want == nil {
				if ok {
					t.Errorf("EditTargets(%q) = %q, want 形に合わない", tt.command, got)
				}

				return
			}

			if !ok || !slices.Equal(got, tt.want) {
				t.Errorf("EditTargets(%q) = %q, %v, want %q", tt.command, got, ok, tt.want)
			}
		})
	}
}
