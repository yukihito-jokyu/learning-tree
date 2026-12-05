import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";

// プロジェクト の画面。一覧は #19 が作るまでの仮で、見出しと「プロジェクトを作る」だけを出す
export function ProjectsScreen() {
  return (
    <div className="flex flex-col items-start gap-6 p-8">
      <h1 className="text-title">プロジェクト</h1>
      <Link to="/projects/new" className={buttonVariants()}>
        プロジェクトを作る
      </Link>
    </div>
  );
}
