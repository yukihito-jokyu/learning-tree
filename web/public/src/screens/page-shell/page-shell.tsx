import type { ReactNode } from "react";
import appIconUrl from "@learning-tree/ui/icons/app-icon.svg";

type PageShellProps = {
  children: ReactNode;
};

// 公開ページの全体の枠（デザインの WebHome.dc.html）。上にロゴと名前、下に「見るだけ」の文を置く。
// ロゴはトップへ戻る操作も兼ねる。幅は 1200px までにし、狭い幅では余白を詰める
export function PageShell({ children }: PageShellProps) {
  return (
    <div className="flex min-h-screen flex-col bg-background text-foreground">
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex max-w-300 items-center px-4 py-3 desktop:px-8">
          {/* 名前を横に書くので、ロゴの画像は読み上げない */}
          <a
            href="/"
            className="flex items-center gap-2.5 rounded-md text-foreground no-underline outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          >
            <img src={appIconUrl} alt="" className="size-7.5 shrink-0" />
            <span className="text-subheading">学習ツリー</span>
          </a>
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-300 flex-1 flex-col gap-7 p-4 desktop:p-8">{children}</main>
      <footer className="px-4 py-5 text-center text-caption text-muted-foreground desktop:px-8">
        このページは見るだけです。動画の作成と編集は、持ち主のPCアプリで行います。
      </footer>
    </div>
  );
}
