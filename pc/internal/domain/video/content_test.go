package video_test

import (
	"cmp"
	"errors"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// 設計書の確認条件「readyの動画があり、別の場面に同じナレーションの文が2回あり、場面のsectionの中に<span>で分かれた見出しと
// &nbsp;を含むコードの行がある」の index.html と script.json。
const contentHTML = `<!doctype html>
<html><head><style>h2 { color: red; }</style></head>
<body>
<!-- <section data-scene="comment">消えた場面</section> -->
<main>
  <section data-scene="intro" data-chrome="none">
    <h2 class="h" data-at="0">はじめに、<span class="c-cyan">全部を見る</span></h2>
    <script>const x = "<b>文字</b>";</script>
    <pre class="code">fmt.Println(&quot;a&quot;)
&nbsp;&nbsp;return</pre>
  </section>
  <section data-scene='end'>
    <div data-at="1">おわり &amp; まとめ</div>
  </section>
</main>
<p>場面の外</p>
</body></html>
`

const contentScript = `{
  "title": "見本",
  "voice": null,
  "scenes": [
    {
      "id": "intro",
      "chapter": "はじめに",
      "lines": [
        "同じ文です。",
        { "name": "split", "text": "名前の付いた文です。" }
      ]
    },
    { "lines": ["同じ文です。", "最後の文です。"], "id": "end" }
  ],
  "tail": 1.0
}
`

func TestParseContentScenes(t *testing.T) {
	t.Parallel()

	got := parseContent(t).Scenes()

	tests := []struct {
		scene string
		want  string
	}{
		{
			scene: "intro",
			want: "texts: 0 text はじめに、 | 1 text 全部を見る | 2 code fmt.Println(\"a\")\n\u00a0\u00a0return\n" +
				"narrations: 0 narration 同じ文です。 | 1 narration 名前の付いた文です。",
		},
		{
			scene: "end",
			want:  "texts: 0 text おわり & まとめ\nnarrations: 0 narration 同じ文です。 | 1 narration 最後の文です。",
		},
	}

	if len(got) != len(tests) {
		t.Fatalf("Scenes() = %d scenes, want %d", len(got), len(tests))
	}

	for i, tt := range tests {
		t.Run(tt.scene, func(t *testing.T) {
			t.Parallel()

			if got[i].ID != tt.scene {
				t.Fatalf("scene id = %s, want %s", got[i].ID, tt.scene)
			}

			text := "texts: " + describe(got[i].Texts) + "\nnarrations: " + describe(got[i].Narrations)
			if text != tt.want {
				t.Errorf("scene =\n%s\nwant\n%s", text, tt.want)
			}
		})
	}
}

func TestContentApply(t *testing.T) {
	t.Parallel()

	c := parseContent(t)
	heading := elementOf(t, c, "intro", video.TargetText, "全部を見る")
	code := elementOf(t, c, "intro", video.TargetText, "fmt.Println(\"a\")\n\u00a0\u00a0return")
	same := elementOf(t, c, "end", video.TargetNarration, "同じ文です。")
	named := elementOf(t, c, "intro", video.TargetNarration, "名前の付いた文です。")

	tests := []struct {
		name       string
		edits      [][4]string
		wantHTML   string
		wantScript string
		wantErr    error
	}{
		{
			name:     "見出しの後半だけを文字参照で書き戻す",
			edits:    [][4]string{{"intro", "text", heading.ElementID, "<全部> & 確かめる"}},
			wantHTML: strings.Replace(contentHTML, "全部を見る", "&lt;全部&gt; &amp; 確かめる", 1),
		},
		{
			name:     "コードの行の改行しない空白は &nbsp; に戻す",
			edits:    [][4]string{{"intro", "text", code.ElementID, "fmt.Println(\"b\")\n\u00a0\u00a0return"}},
			wantHTML: strings.Replace(contentHTML, "fmt.Println(&quot;a&quot;)", "fmt.Println(\"b\")", 1),
		},
		{
			name:       "同じ文が2回あっても指した文だけを変え、<>& を文字参照にしない",
			edits:      [][4]string{{"end", "narration", same.ElementID, "<直した> & 文"}},
			wantScript: strings.Replace(contentScript, `["同じ文です。"`, `["<直した> & 文"`, 1),
		},
		{
			name:       "オブジェクトの文は text だけを変える",
			edits:      [][4]string{{"intro", "narration", named.ElementID, "直した\"文\""}},
			wantScript: strings.Replace(contentScript, `"名前の付いた文です。"`, `"直した\"文\""`, 1),
		},
		{
			name:     "文字の中の改行しない空白も &nbsp; にする",
			edits:    [][4]string{{"intro", "text", heading.ElementID, "全部 \u00a0"}},
			wantHTML: strings.Replace(contentHTML, "全部を見る", "全部 &nbsp;", 1),
		},
		{
			name:    "無い場面は断る",
			edits:   [][4]string{{"none", "text", heading.ElementID, "x"}},
			wantErr: video.ErrInvalidEdits,
		},
		{
			name:    "同じ要素を2回直すのは断る",
			edits:   [][4]string{{"intro", "text", heading.ElementID, "a"}, {"intro", "text", heading.ElementID, "b"}},
			wantErr: video.ErrInvalidEdits,
		},
		{
			name:    "ハッシュが違えば断る",
			edits:   [][4]string{{"intro", "text", elementIndex(heading) + ":000000000000", "a"}},
			wantErr: video.ErrInvalidEdits,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			html, script, err := c.Apply(newEdits(t, tt.edits))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Apply() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			wantHTML, wantScript := cmp.Or(tt.wantHTML, contentHTML), cmp.Or(tt.wantScript, contentScript)

			if string(html) != wantHTML {
				t.Errorf("html =\n%s\nwant\n%s", html, wantHTML)
			}

			if string(script) != wantScript {
				t.Errorf("script =\n%s\nwant\n%s", script, wantScript)
			}
		})
	}
}

func TestContentStale(t *testing.T) {
	t.Parallel()

	c := parseContent(t)
	heading := elementOf(t, c, "intro", video.TargetText, "全部を見る")
	index := elementIndex(heading)

	tests := []struct {
		name      string
		elementID string
		want      bool
	}{
		{name: "今のハッシュ", elementID: heading.ElementID, want: false},
		{name: "古いハッシュ", elementID: index + ":abcdefabcdef", want: true},
		{name: "無い要素は見ない", elementID: "99:abcdefabcdef", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			e, err := video.NewEdit("intro", "text", tt.elementID, "x")
			if err != nil {
				t.Fatalf("NewEdit() error = %v", err)
			}

			if got := c.Stale([]video.Edit{e}); got != tt.want {
				t.Errorf("Stale() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewEdit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		target    string
		elementID string
		value     string
		wantErr   error
	}{
		{name: "文字", target: "text", elementID: "0:0123456789ab", value: "直す"},
		{name: "ナレーション", target: "narration", elementID: "12:0123456789ab", value: "直す"},
		{name: "知らない種類", target: "image", elementID: "0:0123456789ab", value: "直す", wantErr: video.ErrInvalidEdits},
		{name: "番号が無い", target: "text", elementID: "0123456789ab", value: "直す", wantErr: video.ErrInvalidEdits},
		{name: "負の番号", target: "text", elementID: "-1:0123456789ab", value: "直す", wantErr: video.ErrInvalidEdits},
		{name: "短いハッシュ", target: "text", elementID: "0:0123", value: "直す", wantErr: video.ErrInvalidEdits},
		{name: "16進でない", target: "text", elementID: "0:0123456789zz", value: "直す", wantErr: video.ErrInvalidEdits},
		{name: "空白だけ", target: "text", elementID: "0:0123456789ab", value: " \n", wantErr: video.ErrInvalidEdits},
		{
			name: "4000文字まで", target: "narration", elementID: "0:0123456789ab", value: strings.Repeat("あ", 4000),
		},
		{
			name: "4001文字", target: "narration", elementID: "0:0123456789ab", value: strings.Repeat("あ", 4001),
			wantErr: video.ErrInvalidEdits,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := video.NewEdit("intro", tt.target, tt.elementID, tt.value); !errors.Is(err, tt.wantErr) {
				t.Errorf("NewEdit() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func parseContent(t *testing.T) *video.Content {
	t.Helper()

	c, err := video.ParseContent([]byte(contentHTML), []byte(contentScript))
	if err != nil {
		t.Fatalf("ParseContent() error = %v", err)
	}

	return c
}

func elementOf(t *testing.T, c *video.Content, scene string, target video.Target, value string) video.Element {
	t.Helper()

	for _, s := range c.Scenes() {
		if s.ID != scene {
			continue
		}

		all := s.Texts
		if target == video.TargetNarration {
			all = s.Narrations
		}

		for _, el := range all {
			if el.Value == value {
				return el
			}
		}
	}

	t.Fatalf("no element %q in scene %s", value, scene)

	return video.Element{}
}

func newEdits(t *testing.T, raw [][4]string) []video.Edit {
	t.Helper()

	edits := make([]video.Edit, 0, len(raw))

	for _, e := range raw {
		edit, err := video.NewEdit(e[0], e[1], e[2], e[3])
		if err != nil {
			t.Fatalf("NewEdit() error = %v", err)
		}

		edits = append(edits, edit)
	}

	return edits
}

// elementIndex は、要素の ID の頭の、場面の中の順番を返す。
func elementIndex(el video.Element) string {
	index, _, _ := strings.Cut(el.ElementID, ":")

	return index
}

// describe は、要素を「順番 種類 文」の並びの文にする。順番は要素の ID の頭から取る。
func describe(elements []video.Element) string {
	parts := make([]string, 0, len(elements))

	for _, el := range elements {
		parts = append(parts, elementIndex(el)+" "+string(el.Kind)+" "+el.Value)
	}

	return strings.Join(parts, " | ")
}
