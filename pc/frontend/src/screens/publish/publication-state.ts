// プロジェクトの公開の状態（publish/common.md の ST005）の、画面に出す文と札の色。文は ui.md の「表示状態」のとおり
export type PublicationStatus = { label: string; badge: "default" | "success" | "warning" };

const statuses: Record<string, PublicationStatus> = {
  unpublished: { label: "公開していない", badge: "default" },
  preparing: { label: "公開の準備中", badge: "warning" },
  published: { label: "公開中", badge: "success" },
  updating: { label: "反映中", badge: "warning" },
  stopping: { label: "公開をやめている", badge: "warning" },
};

export function publicationStatus(state: string): PublicationStatus {
  return statuses[state] ?? { label: state, badge: "default" };
}

// 欄に公開リンクを出すか。公開していないときは、まだ開けないので確かめの画面にだけ出す（人が決めた（2026-12-09、PR #253 の質問で答えた））
export function showsPageLink(state: string, pageUrl: string): boolean {
  return pageUrl !== "" && state !== "unpublished";
}

// 選んだプロジェクトの欄と表の札。公開中で、まだ載っていない動画があれば「公開中 · 反映待ちあり」（warning）にする
// （デザインの Publish.dc.html。ui.md の5つの文の「公開中」に、反映を待つ動画があることを添える。人が決めた（2026-12-09、PR #253 の質問で答えた））
export function publicationBadge(state: string, pendingCount: number): PublicationStatus {
  if (state === "published" && pendingCount > 0) {
    return { label: "公開中 · 反映待ちあり", badge: "warning" };
  }
  return publicationStatus(state);
}
