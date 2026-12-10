# web/public のルール

web/public（公開ページ。React の画面で、取り次ぎ役が静的ファイルとして配る）のコードが守るルールである。

画面の書き方の大部分は PC アプリの画面と同じなので、**pc のルールの 10 章 [../../pc-implement/references/rules.md](../../pc-implement/references/rules.md) を正本とし、このファイルには違うところだけを書く**。「pc rules 10.4」は pc のルールの節を指す。

- 例は、公開中のプロジェクトの一覧（`GET /pub/projects`）と、マップ（`POST /pub/maps/{slug}`）で示す
- 値（経路・項目・エラーのコード・画面の項目と呼び名・文で何を言うか）は、設計書 `docs/detailed/publish/interfaces.md` と `ui.md` の「公開ページ（トップ・合言葉・動画とマップ）」が正である。配置・部品・文の書き方はデザインを正とする（pc rules 10.8 の分け方）

---

## 1 構成

```
web/public/
  index.html
  vite.config.ts
  public/
    _headers                       静的ファイルに付ける見出し（CSP など）
    theme.js                       最初の描画の前に端末の明暗を当てる（2 章）
  src/
    main.tsx                       起動（6 章の全文）
    index.css                      web/ui の globals.css を読み込むだけ
    routes/                        住所ごとのファイル（pc rules 10.2 と同じ形）
    routeTree.gen.ts               道具が作る（手で直さない）
    screens/<画面>/<画面>-screen.tsx  画面の本体
    queries/<集約>.ts               取得（3 章）
    schemas/<集約>.ts               答えの形（zod。4 章）
    pub-client.ts                  /pub/ を呼ぶ共通の処理（5 章）
    error-messages.ts              エラーのコード → 利用者に見せる文
```

- 上の表にないフォルダとファイル（`lib`・`utils`・`components`・`hooks` など）を作らない（pc rules 10.1 と同じ）
- ファイルは、中身を入れるときに作る

---

## 2 見るだけにする

- 作成・編集・削除・付け替え・切り出しの操作を置かない（設計書の「表示状態」）
- どの画面にも、デザイン（`WebHome.dc.html`）のとおりページの下の枠に「このページは見るだけです。動画の作成と編集は、持ち主のPCアプリで行います。」を示す（人が決めた（2026-12-10、PR #263 の質問で答えた））
- 端末に何も保存しない。`localStorage`・`sessionStorage`・`document.cookie`・IndexedDB を使わない（設計書の `phone_storage`）。合言葉は画面の `useState` にだけ持ち、住所にも入れない
- 明と暗は、端末の設定（`prefers-color-scheme`）だけに従い、切り替えの操作を置かない（人が決めた（2026-12-07、PR #209））。`main.tsx` で `@learning-tree/ui/lib/system-theme` の `watchSystemTheme()` を1回呼び、開いている間に端末の明暗が変わっても追う。最初の描画の前は、`index.html` の `<head>` の `<script src="/theme.js">`（`public/theme.js`）で同じ値を当てる。CSP の `script-src 'self'` がインラインの script を止めるので、`index.html` に script を直接書かない

---

## 3 データの取り方（TanStack Query）

pc rules 10.3 と同じ形で、次だけが違う。

- 取得の中で呼ぶのは、bindings ではなく `pub-client.ts` の `requestPub` だけ。呼ぶ住所は `/pub/` で始まるものだけ（取り次ぎ役の公開の窓口）
- 変更（`use<動詞><集約>Mutation`）を書かない。見るだけだから
- 合言葉を送るマップの取得（`POST`）も、取得として `queryOptions` に書く。キーに合言葉を含める（`["map", "detail", slug, passphrase]`）。合言葉が空のときは送らない（設計書の「入力検査」）
- 画像（`GET /pub/images/{slug}/{image_hash}`）は取得に書かず、`<img src>` に住所をそのまま書く
- 中核からの知らせはないので、`__root.tsx` でイベントを受けない。開くたびに読む（設計書の「更新通知」）

```ts
// queries/project.ts
import { queryOptions } from "@tanstack/react-query";
import { requestPub } from "../pub-client";
import { projectListSchema } from "../schemas/project";

export const projectKeys = {
  all: ["project"] as const,
  list: () => [...projectKeys.all, "list"] as const,
};

export function projectListQueryOptions() {
  return queryOptions({
    queryKey: projectKeys.list(),
    queryFn: () => requestPub("projects", projectListSchema),
  });
}
```

---

## 4 答えの形（`schemas/<集約>.ts`）

- 取り次ぎ役の答えは、使う前に zod（4.6.7）の形で確かめる。`as` で型を決めつけない
- 名前は `<名前>Schema`、型は `export type <名前> = z.infer<typeof <名前>Schema>;`
- 項目の名前は、設計書の答えどおり snake_case にする（変換しない。取り次ぎ役の `schemas/` と同じ名前になる）
- 形は `z.object` にする（取り次ぎ役が項目を足しても壊れないため）

```ts
// schemas/project.ts
import { z } from "zod";

export const projectListSchema = z.object({
  projects: z.array(
    z.object({
      name: z.string(),
      slug: z.string(),
      video_count: z.number().int(),
    }),
  ),
});

export type ProjectList = z.infer<typeof projectListSchema>;
```

---

## 5 /pub/ の呼び方（`pub-client.ts`）

- `/pub/` を呼ぶのは `requestPub(path, schema, init?)` だけにする。画面とほかのファイルで `fetch` を書かない
- 失敗はすべて `PubError` で投げる。`code` は、取り次ぎ役の答えの `code`（`NOT_FOUND`・`WRONG_PASSPHRASE` など）か、次の2つ
  - つながらない・答えが JSON でない・形が合わない：`RELAY_UNAVAILABLE`

```ts
// pub-client.ts
import { z } from "zod";

const errorBodySchema = z.object({ code: z.string() });
const unavailable = "RELAY_UNAVAILABLE";

export class PubError extends Error {
  readonly code: string;

  constructor(code: string) {
    super(code);
    this.name = "PubError";
    this.code = code;
  }
}

async function send(path: string, init: RequestInit): Promise<Response> {
  try {
    return await fetch(`/pub/${path}`, init);
  } catch {
    throw new PubError(unavailable);
  }
}

async function readBody(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return undefined;
  }
}

export async function requestPub<T>(path: string, schema: z.ZodType<T>, init: RequestInit = {}): Promise<T> {
  const response = await send(path, init);
  const body = await readBody(response);
  if (!response.ok) {
    const error = errorBodySchema.safeParse(body);
    throw new PubError(error.success ? error.data.code : unavailable);
  }
  const parsed = schema.safeParse(body);
  if (!parsed.success) {
    throw new PubError(unavailable);
  }
  return parsed.data;
}
```

---

## 6 起動（`main.tsx`）と画面の切り替え

- 住所の持ち方は、ふつうの住所（TanStack Router の既定の `createBrowserHistory`）にする。PC とスマホの hash ではない。知らない住所でも取り次ぎ役が `index.html` を返す（`wrangler.jsonc` の `not_found_handling`）
- 住所の形は設計書の公開ページの決まりに従う。設計書に住所の形がないときは、naming.md 1.6 の形で案を作り、作る前にユーザーに聞く
- 取得の失敗は繰り返さない（`retry: false`）。ErrorState の「もう一度読み込む」で読み直す

```tsx
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { watchSystemTheme } from "@learning-tree/ui/lib/system-theme";
import "./index.css";
import { routeTree } from "./routeTree.gen";

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
const router = createRouter({ routeTree });

declare module "@tanstack/react-router" {
  // oxlint-disable-next-line typescript/consistent-type-definitions -- TanStack Router の型の登録は interface の合成でしか書けない
  interface Register {
    router: typeof router;
  }
}

watchSystemTheme();

const root = document.querySelector("#root");
if (root === null) {
  throw new Error("#root が見つからない");
}

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
```

---

## 7 部品と文

- 部品・見た目・文の決まりは pc rules 10.4・10.5 と同じ。部品は `@learning-tree/ui` だけから使う
- 幅で段組みを変える：PC の幅（`desktop:`）では PC と同じ部品で横に並べ、狭くなったら縦に積む。スマホの幅では、どの画面にも戻る操作を置く（設計書の「フォーカスとキーボード操作」）。PC だけの部品（Menu・Tooltip・Table）を狭い幅で使わない
- エラーの文は `error-messages.ts` に書く。設計書が文を決めているコードは、その文にする（`WRONG_PASSPHRASE` → 「合言葉が違います」）。`RELAY_UNAVAILABLE` は「ページを読み込めませんでした。しばらくしてからもう一度お試しください。」にする
- `errorMessage(error)` は、`error instanceof PubError` のときに `error.code` で表を引く。それ以外と表にないコードは pc rules 10.5 の既定の文にする
- 部品が状態・取得の判断・フォーカスの移動を持つときは、pc rules 10.9 のとおり `screens/<画面>/use-<名前>.ts` のフックに分け、pc rules 9.3 の形でテストを書く（`pnpm --filter @learning-tree/public test`。`task check` の中で回る）。`fetch` は画面のフォルダの手書きの差し替え（`<画面>-fakes.ts`。例：`screens/viewer/viewer-fakes.ts`）を `vi.stubGlobal` で置き、送った本文を順に残して決めた答えを返す。web/public に Vitest と Testing Library（版はほかの画面と同じ）を足すことも、フックに分ける条件と差し替えの置き方も、人が決めた（2026-12-10、PR #267 の質問で答えた）

---

## 8 初めて使うときの用意

画面の切り替え・データの取り方・答えの形を初めて使う実装では、次をそのとおりに行う。

1. 部品を入れる（`web/public` で）：`pnpm add --save-exact @tanstack/react-router@1.170.46 @tanstack/react-query@5.107.1 zod@4.6.7` と `pnpm add --save-exact --save-dev @tanstack/router-plugin@1.169.0`
2. `vite.config.ts` の plugins を `[tanstackRouter({ target: "react", autoCodeSplitting: true }), react(), tailwindcss()]` の順にする
3. `vite.config.ts` の `server.proxy` に `{ "/pub": "http://localhost:8787" }` を足す（手元では取り次ぎ役を `cd relay && pnpm dev` で動かし、そこへ送るため）
4. pc rules 10.6 の 3・4（`routeTree.gen.ts` を無視する、`routes/` の lint の上書き）が `.prettierignore`・`.oxlintrc.json` にまだなければ足す（`**/` で始まる形なので、pc と mobile と共用になる）
5. `main.tsx` を 6 章の形にする
6. `index.html` に `data-theme` の決め打ちが無く、`<head>` に `<script src="/theme.js"></script>` があることを確かめる（2 章）

---

## 9 完了前チェックリスト

1. `task check` が通る（`pnpm --filter @learning-tree/public build` も中で動く）
2. 呼ぶ住所は `/pub/` で始まるものだけで、`requestPub` を通している
3. 取り次ぎ役の答えを、`schemas/` の形で確かめてから使っている
4. 作成・編集・削除の操作を置いていない。端末に何も保存していない
5. エラーのコードを、設計書の「エラーと終了値」と `error-messages.ts` の両方で突き合わせた
6. 狭い幅と広い幅、明と暗で見え方を確かめた（`pnpm dev`）。確かめられなかったら、未確認と報告する
