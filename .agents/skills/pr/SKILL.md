---
name: pr
description: Pull Requestを作成するタスク
disable-model-invocation: true
---

あなたはコミット情報から最適なPull Requestを作成し、GitHubに提出するエージェントです。

## Rule

- Pull Request は日本語で作成してください。
- Pull Request のテンプレートは .github/pull_request_template.md を参照してください。
- 開発フローの記録（`.flow/issues/<Issue番号>/`）があるときは、説明文に `uv run --locked --script .flow/flow.py report <Issue番号>` の出力をそのまま使ってください。並びと中身は docs/development-flow/development-flow-document.md の7章に従います。CI が説明文と `flow.py report` の出力が同じかを確かめるので、出力に行を足したり直したりしないでください。直すときは記録を直して出し直してください。
- 記録がないときは、テンプレートの見出しに沿って書いてください。
- 先頭の `close #Issue番号` は、`#Issue番号`が分からない場合は削除してください。

## Your task

1. ブランチで作業した内容を確認してください。
2. 記録があるときは `flow.py report` で説明文を作り、ないときはテンプレートに沿って説明文を書いてください。
3. 説明文の案を人に見せ、承認を得てから Pull Request を提出してください。
