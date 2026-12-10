import { createFileRoute } from "@tanstack/react-router";
import { parseViewerSearch } from "../../../screens/viewer/viewer-search";
import { ViewerScreen } from "../../../screens/viewer/viewer-screen";

// プロジェクトの公開ページ（PC の Slug.PagePath と同じ住所 /p/<slug>）。v は再生する動画、t はその中の始める時刻（ミリ秒）
export const Route = createFileRoute("/p/$slug/")({ component: ViewerScreen, validateSearch: parseViewerSearch });
