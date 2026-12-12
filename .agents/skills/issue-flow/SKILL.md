---
name: issue-flow
description: 1つの issue を、実装・見直し・develop への merge まで、その issue の中だけでやり切る。完了条件を issue の本文に置き、未定義が出たら issue に記録して、人の承認を取ってから完了条件を変える。/issue-flow <issue番号> で呼ぶ。
disable-model-invocation: true
---
<!-- create-flow -->

# issue-flow

base プラグインのルートは、`~/.claude/plugins/cache/*/base/*/skills/base-mode/SKILL.md` に一致するパスのうち最も新しい版の、`skills/` の 1 つ上のフォルダである。このフローの `skills/...` のパスは、そのルートから読む。

## 目的

引数の issue 1つを、完了条件をすべて満たした PR が develop へ merge されるところまで進める。新しい issue は作らない。merge したら止まる。

## 土台

- base のスキル：`skills/base-mode/SKILL.md`、`skills/teach/SKILL.md`（中で `skills/how/SKILL.md` と `skills/why/SKILL.md` を使う）、`skills/unslop/SKILL.md`
- 原則：`skills/principle-never-block-on-the-human/SKILL.md`、`skills/principle-prove-it-works/SKILL.md`、`skills/principle-sequence-verifiable-units/SKILL.md`
- プロジェクトのスキル：`.agents/skills/lt-mode/SKILL.md` と、その `playbooks/` の feature・bug-fix・refactoring・prototype・opening-a-pr・review・babysit・autonomous-run、`.agents/skills/pr/SKILL.md`、`.agents/skills/commit/SKILL.md`

## 手順

1. **着手する。** 引数に issue 番号が無ければ、issue を作らずに止まって番号を聞く。`gh issue view <番号> --comments` で issue を読み、lt-mode（`.agents/skills/lt-mode/SKILL.md`）を Read して「必ずすること」「任せる範囲」「作業役」に従う。最初の返答で、issue のゴールと、それを満たすいちばん小さい変更を言い直す。作業はリポジトリの直下の `.claude/worktrees/<番号>` の worktree で行い、以後のコマンドと `task check` はすべてその中で回す。元のフォルダで回すと、ほかの作業の worktree まで検査にかかるからである。枝 `feature/<番号>` か、`gh pr list --head feature/<番号> --state open` で見つかる開いた PR がもうあれば、新しく切らずにその続きから入る。先に `git fetch origin feature/<番号>` を回し、worktree が無ければ `git worktree add .claude/worktrees/<番号> feature/<番号>` で作る。手元の枝がリモートより古ければ、worktree の中で `git pull --ff-only` を回す。無ければ `git fetch origin develop` の後、`git worktree add -b feature/<番号> .claude/worktrees/<番号> origin/develop` で枝と worktree を作る。
2. **完了条件を置く。** 本文に `## 完了条件` が無ければ、「やりたいこと」「範囲の外」と、「元の設計書」が指す確かめ方から書き起こし、本文の末尾に足す（`gh issue edit <番号> --body-file <file>`）。箇条は、確かめられる文のチェックボックスにする。その下に `### 変えた記録` を置く。最初の書き起こしは承認を待たずに進める。
3. **実装する。** lt-mode の表で手順書（feature・bug-fix・refactoring）を選び、その手順に従う。ただし次の3つの決まりは、このフローの決まりに置き換える。
   - 手順書の「issue が無ければ作る」（feature・bug-fix・refactoring の1、prototype の2）、「別の issue に分ける」（refactoring の前書き、prototype の7、autonomous-run の6）、「作業ごとの issue → 枝」（autonomous-run の3）は使わない。段階はこの PR の中のコミットで分ける。試作はこの issue の枝の上で行って捨て、わかったことはこの issue のコメントに残す。
   - 見つけたものは、完了条件に関係が無くても、この issue の PR で直す。完了条件に無いものを直すときは、先に手順4の形で issue のコメントに記録し、手順5で完了条件に足す承認を取る。直しはそれだけのコミットに分ける。
   - lt-mode の「筋のよい既定を選んで、PR のトレードオフに書く」は、完了条件が変わらない内部の作り方の選択にだけ使う。使う人に見える振る舞いや範囲が決まっていないときは、手順4に回す。
4. **不明点が本当に不明かを確かめる。** 次の順に当たり、どこで何を見たかを控える。
   1. issue の本文とコメント、「先に要る issue」と「範囲の外」に挙がった issue
   2. 設計書（`docs/requirement/`・`docs/basic-design/`・`docs/detailed/`）
   3. コードと記録（`git log`、PR の議論）。経緯を調べるときは **why** スキル（`skills/why/SKILL.md`）を Read して従う
   4. 試せば決まるものは、lt-mode の prototype（`.agents/skills/lt-mode/playbooks/prototype.md`）で試す

   それでも決まらないものだけを未定義とし、issue のコメントに記録する。書くのは、何が決まっていないか、見た場所（ファイルと行、issue と PR の番号）、選べる形、完了条件の変更案である。続けて手順5に進む。
5. **完了条件の変更の承認を取る。** **teach** スキル（`skills/teach/SKILL.md`）を Read して従い、説明を md に書く。
   - md は `.issue-flow/<番号>/criteria-<回>.md` に書く（`.gitignore` 済み）。決まっていないことを例と図で示し、選べる形ごとに作るものと作らないものを書き、変える前と後の完了条件を並べる
   - `code .issue-flow/<番号>/criteria-<回>.md` で VS Code に開く
   - 聞く前に、その変更に関わらない部分を作業役に任せる。AskUserQuestion は答えが来るまで流れを止めるので、聞いた後には任せられない
   - AskUserQuestion で聞く。選択肢は「承認する」「ここをもっと詳しく」「別の形にする」「変えない」の4つにし、各選択肢の説明に、その場合に作るものと作らないものを書く。「もっと詳しく」か「別の形にする」が選ばれたら、md を次の回として書き直して開き、同じ質問をする。「承認する」か「変えない」が選ばれるまで繰り返す。理解を試す問いは出さない
   - 承認されたら、本文の完了条件を書き換え、`### 変えた記録` に1行足す。書くのは、日付、何を変えたか、「人が承認」、手順4の記録のコメントへのリンクである。人が答えていない案に「人が承認」と書かない
   - 「変えない」が選ばれたら、範囲の外の直しは行わない。未定義は、今の完了条件の読みで進めると決める。どちらも、手順4の記録のコメントへのリンクを付けた新しいコメントに書く
6. **PR を出す。** lt-mode の opening-a-pr と pr スキルに従う。`## 確かめたこと` には、完了条件の箇条ごとに、確かめたコマンドと結果を書く。画面を変えたときは、review.md の「画面の画像と動画」の形で、画像と操作の動画を置く。確かめられなかった箇条は、そう書く。
7. **見直す。** lt-mode の review（`.agents/skills/lt-mode/playbooks/review.md`）の1〜8に従う。見直しの作業役には、受け入れ条件の場所として、issue 本文の `## 完了条件` を渡す。画面で見て分かる指摘と直しには、review.md の3と6のとおりに画像と動画を付ける。見直しで出た未定義は手順4に回す。
8. **merge する。** review.md の9に従う。ただし次の3点を変える。
   - merge の条件に2つ足す。完了条件の全部の箇条に、PR の `## 確かめたこと` の実物の証拠があること。承認を待っている完了条件の変更が無いこと。満たせなければ merge せずに止まり、何が足りないかを伝えて聞く
   - develop との衝突は、babysit の3の `git merge origin/develop` ではなく、rebase して `git push --force-with-lease` で解く。PR の枝にだけ行い、共有の枝への force-push は止まって聞く
   - merge の前に、issue 本文の完了条件のチェックボックスを埋める

   merge したら、元のフォルダから `git worktree remove .claude/worktrees/<番号>` と `git branch -d feature/<番号>` で worktree と手元の枝を消し、止まる。review.md の10（次の issue に移る）は行わない。

## このプロジェクトでは

- 完了と言う前に `task check` を通す。
- main への merge と、ほかの止まる操作は、lt-mode の「任せる範囲」のとおり人に聞く。
- 作業役のモデルは、lt-mode の「作業役」の節のとおりにする。

## このユーザーの好み

- 完了条件は issue の本文の末尾に置く。承認を取るのは途中の変更だけで、最初の書き起こしには取らない。
- 範囲の外で見つけたものも、新しい issue にせず、この PR で直す。完了条件に足す承認は取る。
- 承認の説明は md に書いて `code` で開き、答えが出るまで説明を重ねる。
- 質問は選択式にし、判断に要る中身（作るものと作らないもの）を選択肢の説明に入れる。

## 変えない線

このフローを後で直すエージェントは、次の原則を弱める変更をそのまま入れない。原則を守る形に直して提案する。

- `skills/principle-prove-it-works/SKILL.md`：完了条件の箇条ごとに、実物の証拠を PR に残す。条件を緩めて完了にしない
- `skills/principle-never-block-on-the-human/SKILL.md`：承認を待つ間も、関わらない部分は進める。人に聞くのは、手順4で決まらなかったものだけ
- `skills/principle-sequence-verifiable-units/SKILL.md`：範囲の外の直しも、確かめられる単位のコミットに分ける
- `skills/teach/SKILL.md`：説明は会話にし、理解を試す問いを出さない
