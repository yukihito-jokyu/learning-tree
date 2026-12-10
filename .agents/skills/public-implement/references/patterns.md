# web/public のパターンごとの手順

依頼をこのファイルの節に振り分け、その節の手順を上から順に行う。「rules 3」はこのスキルの [rules.md](rules.md)、「pc rules 10.2」は pc のルール [../../pc-implement/references/rules.md](../../pc-implement/references/rules.md) の節を指す。

---

## 1 取り次ぎ役から読む値を足す（例：公開中のプロジェクトの一覧）

1. 設計書 `docs/detailed/publish/interfaces.md` の窓口の節で、経路・方法・答えの項目・エラーのコードを書き出す
2. 取り次ぎ役にまだその窓口がなければ、先に relay-implement で作る
3. **形**：`schemas/<集約>.ts` に答えの形を書く（rules 4）
4. **取得**：`queries/<集約>.ts` にキーと `<集約><操作>QueryOptions()` を書く（rules 3）
5. **文**：設計書のエラーのコードを `error-messages.ts` に足す（rules 7）
6. 画面から使うなら、2 節に進む

---

## 2 画面を足す

1. pc rules 10.8 の表の「公開ページ（web/public）」の行でデザインのファイルを読み、配置・部品・モーダルか画面かを決める。項目と機能は設計書の ui.md から取る
2. 住所を決め、`routes/<住所>/index.tsx` を作る（pc rules 10.2。住所の形は rules 6）。初めてなら rules 8 の用意を先に行う
3. `screens/<画面>/<画面>-screen.tsx` に `export function XxxScreen()` を書く
4. 読み込み中・失敗・空・中身の4つの表示を書く（pc rules 10.3 の順）
5. 「見るだけ」の文を示す（rules 2）
6. 狭い幅で縦に積み、戻る操作を置く（rules 7）

```tsx
// screens/projects/projects-screen.tsx
import { useQuery } from "@tanstack/react-query";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { LstIcon } from "@learning-tree/ui/icons/lst";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions } from "../../queries/project";
import { ProjectList } from "./project-list";

export function ProjectsScreen() {
  const projects = useQuery(projectListQueryOptions());

  if (projects.isPending) {
    return <Skeleton className="h-14 w-full" />;
  }
  if (projects.isError) {
    const text = errorMessage(projects.error);
    return (
      <ErrorState
        icon={<LstIcon />}
        title={text.title}
        description={text.description}
        onRetry={() => void projects.refetch()}
      />
    );
  }
  if (projects.data.projects.length === 0) {
    return <EmptyState icon={<LstIcon />} title="公開中のプロジェクトはありません。" description="公開されると、ここに並びます。" />;
  }
  return <ProjectList projects={projects.data.projects} />;
}
```

---

## 3 合言葉の要るマップを開く

1. 画面に TextField（合言葉）と主ボタン（「見る」）を置き、合言葉は `useState` にだけ持つ（rules 2）
2. 最初は合言葉なしで取る：`useQuery(mapQueryOptions(slug, sent ?? ""))` の `sent` は送った合言葉で、送るまでは `undefined`（`useViewerMap`。人が決めた（2026-12-10、PR #267 の質問で答えた））。誰でも見られるプロジェクトはそのまま見られ、合言葉の要るものは `PASSPHRASE_REQUIRED` が返る。`enabled: passphrase !== ""` で止めると、誰でも見られるプロジェクトが開けない（#89 で直した）。「空なら送らない」は、入力欄の空の合言葉を送らないことで守る
3. `mapQueryOptions` は `requestPub(\`maps/${slug}\`, mapResponseSchema, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(passphrase === "" ? {} : { passphrase }) })` を呼ぶ。取り次ぎ役は Content-Type が application/json でない要求を INVALID_INPUT で断る（interfaces.md「マップの情報を取る」）。間違えた合言葉を自動で送り直して回数を使わないよう、`refetchOnWindowFocus` と `refetchOnReconnect` を `false` にする。同じ合言葉を送り直すときはキーが同じなので `refetch` する
4. `PASSPHRASE_REQUIRED` なら合言葉の入力を出し、`WRONG_PASSPHRASE` なら入力欄の下に FieldError で「合言葉が違います」を出す。`RATE_LIMITED` は設計書の文にする。送っている間も合言葉の入力を出したままにし（`useViewerMap` の `pending`）、主ボタンを押せなくする（人が決めた（2026-12-10、PR #267 の質問で答えた））

---

## 4 lint で止まったとき

pc の patterns 10 の表に従う。public に固有のものは次のとおり。

| 指摘 | 直し方 |
|---|---|
| `no-unsafe-*`（`response.json()` の値） | `unknown` で受け、`schemas/` の形で `safeParse` する |
| `unicorn/prefer-global-this`（`window.matchMedia`） | `globalThis.matchMedia` にする |
