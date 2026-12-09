import { useQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useState } from "react";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { errorMessage, passphraseMessage } from "../../error-messages";
import { mapQueryOptions } from "../../queries/map";
import { LoadError } from "./load-error";
import { MapViewer } from "./map-viewer";
import { PassphraseForm } from "./passphrase-form";

// プロジェクトの公開ページ（設計書「公開ページ（トップ・合言葉・動画とマップ）」）。最初は合言葉なしでマップを取り、
// 合言葉が要る・違う・止めているときは合言葉の入力を出す。送った合言葉は画面の状態にだけ持ち、端末にも住所にも置かない
export function ViewerScreen() {
  const { slug } = useParams({ from: "/p/$slug/" });
  const [sent, setSent] = useState("");
  const map = useQuery(mapQueryOptions(slug, sent));

  if (map.isPending) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-10 w-64" />
        <Skeleton className="aspect-video w-full desktop:w-2/3" />
      </div>
    );
  }
  if (map.isError) {
    const message = passphraseMessage(map.error);
    if (message !== undefined) {
      return (
        <PassphraseForm
          message={message}
          onSubmit={(passphrase) => {
            // 同じ合言葉を送り直すときは、キーが同じなので読み直す
            if (passphrase === sent) {
              void map.refetch();
              return;
            }
            setSent(passphrase);
          }}
        />
      );
    }
    return (
      <LoadError
        text={errorMessage(map.error)}
        onRetry={() => {
          void map.refetch();
        }}
      />
    );
  }
  return <MapViewer slug={slug} map={map.data.map} />;
}
