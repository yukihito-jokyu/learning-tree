// 作成中・完了・失敗のラベル。状態は色だけで伝えず、印と文言を必ず添える（晴天の決まり、F019）。
export type Status = "running" | "done" | "failed" | "waiting";

const LABEL: Record<Status, string> = { waiting: "待ち", running: "作成中", done: "完了", failed: "失敗" };
// 色の意味：完了は success、失敗は danger、作成中は link（文字として使う青）、待ちは muted。
const COLOR: Record<Status, string> = {
  waiting: "var(--muted)",
  running: "var(--link)",
  done: "var(--success)",
  failed: "var(--danger)",
};
const MARK: Record<Status, string> = { waiting: "…", running: "●", done: "✓", failed: "!" };

export function StatusLabel({ status }: { status: Status }) {
  return (
    <span
      data-status={status}
      style={{ color: COLOR[status], font: "500 var(--text-label-size)/var(--text-label-line) var(--font-sans)" }}
    >
      <span aria-hidden="true">{MARK[status]} </span>
      {LABEL[status]}
    </span>
  );
}
