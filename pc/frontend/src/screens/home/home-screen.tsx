// 最初の画面。#15 が全体の枠を作るまでの仮で、見出しだけを出す
export function HomeScreen() {
  return (
    <main className="min-h-screen bg-background p-8 text-foreground">
      <h1 className="text-title">学習ツリー</h1>
    </main>
  );
}
