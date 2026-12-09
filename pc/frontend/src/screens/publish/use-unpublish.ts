import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useUnpublishPublicationMutation } from "../../queries/publication";

export type UnpublishOptions = {
  // 選んだプロジェクトの公開。知らせで読み直したら新しい値で渡し直す
  publication: PublicationResponse;
};

// 選んだプロジェクトの欄の「公開をやめる」の判断（publish/ui.md の「Web公開の管理」の「公開をやめるは「公開をやめる」（確認の後）を
// 呼ぶ」）。確かめのモーダル（やめるに先に移る）を開き、確かめたら送る。
// 公開していないとき以外は出す。準備中・反映中で進めなくなった公開から抜けるのにも使い、公開をやめている間は止まった依頼を
// 作り直すのに使う（設計書の許可状態と遷移「preparing → stopping」「updating → stopping」。デザインは公開中だけに出す。
// 作業役の案（人の確認待ち、#87））
export function useUnpublish({ publication }: UnpublishOptions) {
  const mutation = useUnpublishPublicationMutation();
  const [asking, setAsking] = useState(false);
  const [error, setError] = useState<unknown>(null);

  const confirm = async () => {
    setError(null);
    try {
      await mutation.mutateAsync({ projectId: publication.projectId });
      // やめ終えるのは、取り次ぎ役から消して動画を非公開にした後なので、始めたことを知らせる
      showToast({ message: `「${publication.projectName}」の公開をやめる処理を始めました` });
    } catch (error_) {
      setError(error_);
    }
    setAsking(false);
  };

  const banner: ErrorText | null = error === null ? null : errorMessage(error);

  return {
    canUnpublish: publication.state !== "unpublished",
    asking,
    ask: () => {
      setError(null);
      setAsking(true);
    },
    cancel: () => {
      setAsking(false);
    },
    confirm,
    pending: mutation.isPending,
    // 断られた理由
    banner,
  };
}
