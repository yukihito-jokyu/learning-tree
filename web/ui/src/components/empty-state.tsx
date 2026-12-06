import type { ReactNode } from "react";

// 晴天の EmptyState（rules 3.4）。まだ何も無いことと、増やし方を示す。アイコンは台に乗せない。
// 晴天 3.5 の例外（台に乗せる）から、学習ツリーのデザイン（ProjectList.dc.html の空の表示）に合わせて外した。
// ErrorState はデザインに見本が無いので 3.5 のまま台に乗せる
type EmptyStateProps = {
  icon: ReactNode;
  // 今の状態（「まだありません」）
  title: string;
  // 増やし方
  description: string;
  // 増やすためのボタンかリンク。無くてもよい
  action?: ReactNode;
};

export function EmptyState({ icon, title, description, action }: EmptyStateProps) {
  return (
    <div data-slot="empty-state" className="flex flex-col items-center gap-4 p-8 text-center">
      <div className="text-muted-foreground">{icon}</div>
      <p className="text-subheading">{title}</p>
      <p className="text-label text-muted-foreground">{description}</p>
      {action}
    </div>
  );
}
