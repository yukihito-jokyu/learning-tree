import { ChevIcon } from "@learning-tree/ui/icons/chev";
import { cn } from "@learning-tree/ui/lib/utils";

type HeaderProps = {
  // 画面名。長いと末尾を省略する
  title: string;
  // 戻る操作の名前（「「プロジェクト」に戻る」など）。アイコンだけのボタンなので読み上げに使う
  backLabel: string;
  onBack: () => void;
  className?: string;
};

// 晴天の Header（rules 3.3）。スマホの下の階層の上部に固定し、左に戻る、中央に画面名を置く。最上位の画面では使わない
export function Header({ title, backLabel, onBack, className }: HeaderProps) {
  return (
    <header
      data-slot="header"
      className={cn("sticky top-0 z-10 flex h-13 shrink-0 items-center border-b border-border bg-card px-1", className)}
    >
      <button
        type="button"
        aria-label={backLabel}
        onClick={onBack}
        className="flex size-11 items-center justify-center rounded-sm text-foreground outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
      >
        <ChevIcon className="size-5.5 rotate-180" />
      </button>
      <h1 className="min-w-0 flex-1 truncate text-center text-subheading">{title}</h1>
      {/* 右の操作の場所。題を真ん中に置くため、戻るボタンと同じ幅を空ける */}
      <span className="size-11" aria-hidden="true" />
    </header>
  );
}
