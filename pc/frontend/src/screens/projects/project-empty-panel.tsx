import type { ReactNode } from "react";

type ProjectEmptyPanelProps = {
  // 中に置く EmptyState
  children: ReactNode;
};

// 空の表示を、デザインと同じく枠のある面に乗せる
export function ProjectEmptyPanel({ children }: ProjectEmptyPanelProps) {
  return <div className="rounded-lg border border-border bg-card p-6">{children}</div>;
}
