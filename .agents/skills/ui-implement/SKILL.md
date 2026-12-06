---
name: ui-implement
description: 共通の部品（web/ui/。晴天のデザインシステムを実装した @learning-tree/ui）を触るときに読む葉のスキル。lt-mode の手順書（feature・bug-fix・refactoring など）から読む。shadcn の部品を入れて晴天に合わせて直す、晴天にだけある部品（ListRow・TabBar・Header・EmptyState・ErrorState など）を作る、アイコンを足す、帯のマップと再生の枠の部品を作る、晴天の変更を写す、を扱う。画面（pc・mobile・public）に部品がなくて先に足すときにも読む。
---

# web/ui の実装手順

進め方（振り分け・任せる範囲・PR）は [lt-mode](../lt-mode/SKILL.md) に従う。このスキルは web/ui の決まり・作る順・確かめ方だけを書く。次の2つの文書と一緒に使う。晴天の値は rules.md（晴天 3.5 の写し）が正なので、晴天の Claude Design や pattern は読まなくてよい。画面で使う部品の形（配置・部品の組み立て）を決める・直すときは、学習ツリーの Claude Design「学習ツリー 動画管理アプリ」（読み方と画面ごとのファイルは [../pc-implement/references/rules.md](../pc-implement/references/rules.md) の 10.8）を読み、形はデザインに、値は rules 2 に合わせる。

- [references/rules.md](references/rules.md)：守るルールの全文。晴天の値の書き方の表、部品の表、アイコンの形を含む。番号（「rules 3.1」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例

名前（集約・形・住所・エラーのコード）は、[../pc-implement/references/naming.md](../pc-implement/references/naming.md) の規則と対応表で決める（5つのスキルで共通）。新しい名前を作ったら、その表に行を足す。

## 当てはまる原則

- **怠ける作法**：shadcn の部品はそのまま入れ、rules 3.1 の「直すところ」だけを直す。表にない変更を足さない
- **型で守る**：部品の種類・大きさは `variant` などの props の型で決め、表にない値を渡せなくする
- **使う人の体験を先に**：3つの画面で同じ見え方と操作になるように、晴天の値（rules 2）だけで書く
- **動くことを実物で示す**：部品を画面で開き、明と暗の両方で見え方を確かめる

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| shadcn が土台の部品（rules 3.1 の表で「土台」があるもの） | 1 |
| 晴天にだけある部品（「土台」が「なし」のもの） | 2 |
| アイコン | 3 |
| 帯のマップ・再生の枠 | 4 |
| 晴天の変更を写す | 5 |

次の場面は、聞いて待たずに右のとおり決めて作り、案・理由・根拠を PR のトレードオフに書く（PR の確認を承認として扱う）。references の「作る前にユーザーに聞く」「示して承認を得る」も同じに読む。部品の版は AGENTS.md の決まり（ぴったり固定・公開から7日以上）に従う。

| 場面 | 決め方 |
|---|---|
| rules 3.1 の表にない部品 | 表の部品の組み合わせで作れないかを先に考え、作るなら晴天の値だけで作る |
| rules 2 の表にない値（色・文字のトークンなど）が要る | 表のいちばん近い値を使い、晴天に足す案を書く |
| 再生の枠を初めて作る（YouTube の埋め込み。rules 5） | YouTube の公式の資料で確かめ、根拠の URL を書く |
| naming.md の規則で作れない名前 | 既定値が無いので naming.md に沿う筋のよい案を選ぶ |

## 2. 書く前に読む

1. patterns.md の該当する節を最後まで読む
2. rules.md の 1・2 章と、作る部品の節（3.1 の表の行、3.2〜3.5）を読む
3. 帯のマップと再生の枠は、設計書 `docs/detailed/app/ui.md` の該当する画面の節を読む
4. 画面で使う部品の形を合わせるときは、pc-implement の rules 10.8 の表で、その部品が出る画面のデザインのファイルを読む（Dialog なら `ProjectList.dc.html` の削除の確かめ）
5. `src/components/` の既存の部品を1つ開き、書き方を確かめる

## 3. 順に作る

1. 部品を入れる（土台があれば `pnpm exec shadcn add`）か、ファイルを作る
2. rules 6 の「入れた後に」を行う（土台があるとき）
3. rules 3.1 の「直すところ」と、rules 2 の値の書き方で直す
4. 新しい置き場所なら `package.json` の `exports` に行を足す（rules 1.2）

## 4. 検証する

1. `task fmt` で整形し、`task check` を通す。lint で止まったら patterns.md の「6 lint で止まったとき」に従ってコードを直す。**設定を変えたり `oxlint-disable` を足したりして黙らせない**
2. rules.md の「9 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - rules 3.1 の表の「直すところ」 ⇔ 部品のコードの `className`
   - 部品のコードの値 ⇔ rules 2.2・2.3 の表（表にない `[...]` がないか）
   - `src/` の置き場所 ⇔ `package.json` の `exports`

## 5. 報告する

[lt-mode/worker.md](../lt-mode/worker.md) の報告の形で書く。「確かめたこと」に `task check` の出力の末尾と明と暗で見え方を確かめたかどうかを、「選んだことと理由」に晴天の部品の名前・土台と、入れた部品の版（shadcn が足したものを含む）を入れる。
