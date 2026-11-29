"""開発フローの決まりのうち、検査で使う値の一覧。

値の意味は docs/development-flow/development-flow-document.md の各章にある。
"""

from __future__ import annotations

# 6章 確かさの6つの段階（上ほど確か）
LEVELS = ("確定", "人の承認", "AI一致", "AI単独", "推測", "確かめていない")

# 6章 段階ごとに求める証拠の種類
EVIDENCE_FOR_LEVEL = {
    "確定": "command",
    "人の承認": "answer",
    "AI一致": "reviews",
    "AI単独": "judgment",
}

# 確定の証拠の比べ方。output は終了コードと出力の SHA-256、exit_code は終了コードだけ
# （出力に処理時間などが入って毎回変わるコマンドに使う）
COMPARES = ("output", "exit_code")

EVIDENCE_KINDS = ("command", "answer", "reviews", "judgment", "none")

# 7章 人が見るべき場所に出す段階
LEVELS_TO_LOOK = ("AI一致", "AI単独", "推測", "確かめていない")

# 5章 聞く理由の一覧
REASONS = (
    "ルールが人の承認を求めている",
    "根拠どうしが食い違う",
    "人の意図に関わり、戻せない",
    "戻せず、判定役が一致しない",
)

# 5章 判定の順のどこで決まったか
STEPS = ("ルール", "根拠", "前例", "結果が同じ", "影響の表")

DECIDERS = ("AI", "人")

# 8章 乖離の扱い
HANDLINGS = ("元の設計書を直す", "実装を直す", "乖離のまま記録する")

DIVERGENCE_TIMES = ("計画", "実装")

# 4章 レビュー役の観点と判定役
REVIEW_ROLES = ("仕様", "ルール", "不具合", "壊れる入力", "実装の設計書", "段階", "判定")

# レビュー役の結論。AI一致は、同じ対象（about）に同じ結論が2つ以上そろったときだけ付けられる
REVIEW_CONCLUSIONS = ("問題なし", "問題あり", "判断できない")

# 判定役の結論（5章）。前例が当てはまるか、戻せない決定を聞くか
JUDGE_CONCLUSIONS = ("当てはまる", "当てはまらない", "聞く", "決めてよい")

# 4章 PR に要るレビュー。観点ごとの結論の数の下限。判定役は PR のレビューではないので入れない
PR_REVIEWS_REQUIRED = {"仕様": 2, "ルール": 1, "不具合": 1, "壊れる入力": 1, "実装の設計書": 1, "段階": 1}

# AI一致の証拠にならない結論
CONCLUSIONS_NOT_AGREEMENT = ("判断できない",)

# 10章 部品4 観点ごとのエージェント定義（.claude/agents/<名前>.md）。不具合は /code-review を使う
REVIEW_AGENTS = {
    "仕様": "flow-spec-reviewer",
    "ルール": "flow-rules-reviewer",
    "壊れる入力": "flow-breaker",
    "実装の設計書": "flow-design-reviewer",
    "段階": "flow-level-reviewer",
    "判定": "flow-judge",
}

# 6章 あとで見つかったことの種類（10章 部品6）
FINDING_KINDS = ("人が見つけた", "あとで見つかった誤り", "伝え方のずれ")

# 誤りが出たら仕組みの不備として直す段階（6章）
LEVELS_MUST_NOT_FAIL = ("確定", "人の承認")

# 5章 判定を測って直す。同じ種類（topic）でこの数に達したら、移す候補に出す
OVER_ASK_MIN = 3  # 答えた質問がすべて推奨どおりだった数
UNDER_ASK_MIN = 2  # AI が決めて覆された数

# 2章 主張をどの人の確認で見せるか。書かなければ受け入れ（PR の説明文）
CLAIM_STAGES = ("解釈", "計画", "受け入れ")

# 3章 1つの PR の行数の目安。超えたら PR の説明文の「見てほしいところ」に出す
PR_LINES_GUIDE = 400

# 行数に数えない生成物と記録（git の pathspec）
NOT_COUNTED_PATHS = (
    ".flow/issues",
    "pnpm-lock.yaml",
    "**/*.lock",
    "pc/frontend/bindings",
    "mobile/frontend/bindings",
    "relay/worker-configuration.d.ts",
)

# 2章 issue の種類
ISSUE_KINDS = ("feature", "spike")

# 7章 PR の説明文の見出し。PR テンプレートと同じでなければならない
PR_HEADINGS = (
    "## 1. 決めてほしいこと",
    "## 2. 見てほしいところ",
    "## 3. 具体例の表の結果",
    "## 4. 実装の設計書の、予定と実際の差",
    "## 5. 確かめたことの全部",
)

# 記録のファイルの名前と、中身が辞書か一覧か
RECORD_FILES = {
    "interpretation.yaml": dict,
    "plan.yaml": dict,
    "decisions.yaml": list,
    "questions.yaml": list,
    "claims.yaml": list,
    "reviews.yaml": list,
    "findings.yaml": list,
}

# 具体例の表の行とテストを紐づける印。テストのコードに `flow:#<issue番号>/<例のID>` と書く
TRACE_MARKER = "flow:#{issue}/{example}"

# trace がテストを探すファイル
TEST_FILE_SUFFIXES = ("_test.go", ".test.ts", ".test.tsx", "_test.py")
# Python は test_*.py のテストも数える（flow selftest は unittest の既定の test*.py を流すので、その中の test_ で始まるもの）
TEST_FILE_PY_PREFIX = "test_"
