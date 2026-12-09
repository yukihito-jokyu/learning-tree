import { Link } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import type { ErrorText } from "../../error-messages";

type PublishBannersProps = {
  // 公開する・反映するが断られたときの文。toSettings は YOUTUBE_NOT_CONNECTED で、設定の YouTube への移り方を示す（ui.md の保存結果）
  error: (ErrorText & { toSettings: boolean }) | null;
  // まだ載っていない本数。0 なら出さない
  pendingCount: number;
};

// 選んだプロジェクトの欄の上に出す Banner。断られた理由と、まだ載っていない動画（デザインの Publish.dc.html）
export function PublishBanners({ error, pendingCount }: PublishBannersProps) {
  return (
    <>
      {error === null ? null : (
        <div className="flex flex-col gap-2">
          <Banner kind="destructive" title={error.title} description={error.description} />
          {error.toSettings ? (
            <Link to="/settings" className="self-start text-label text-link underline-offset-4 hover:underline">
              設定の YouTube を開く
            </Link>
          ) : null}
        </div>
      )}
      {pendingCount > 0 ? (
        <Banner
          kind="warning"
          title={`新しい動画 ${pendingCount}本がまだ載っていません`}
          description="できあがった動画を、公開ページに反映します。"
        />
      ) : null}
    </>
  );
}
