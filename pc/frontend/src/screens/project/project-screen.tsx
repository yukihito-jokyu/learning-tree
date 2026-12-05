// プロジェクトの画面。マップ（帯のマップと再生の枠）を作るまでの仮で、見出しだけを出す
export function ProjectScreen() {
  return (
    <div className="flex flex-col gap-2 p-8">
      <h1 className="text-title">プロジェクト</h1>
      <p className="text-body text-muted-foreground">マップはまだ作っていません。</p>
    </div>
  );
}
