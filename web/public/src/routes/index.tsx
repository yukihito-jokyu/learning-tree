import { createFileRoute } from "@tanstack/react-router";
import { ProjectsScreen } from "../screens/projects/projects-screen";

// トップは公開中のプロジェクトの一覧（設計書「公開ページで見る」の処理の流れ1）
export const Route = createFileRoute("/")({ component: ProjectsScreen });
