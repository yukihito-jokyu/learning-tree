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
