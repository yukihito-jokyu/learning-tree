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
// 合言葉が要る・違う・止めているときは合言葉の入力を出す。送った合言葉は画面の状態にだけ持ち、端末にも住所にも置かない。
// 合言葉を送っている間も入力の箱を出したままにし（Skeleton に替えない）、入れた値とフォーカスを残す
export function ViewerScreen() {
  const { slug } = useParams({ from: "/p/$slug/" });
  // 送った合言葉。まだ送っていなければ undefined（合言葉なしで取る）
  const [sent, setSent] = useState<string | undefined>();
  const map = useQuery(mapQueryOptions(slug, sent ?? ""));
  const message = map.isError ? passphraseMessage(map.error) : undefined;

  // 合言葉の答えを待っている間（送った合言葉での初めての読み込み中か、間違えた後の読み直し中）も、合言葉の入力を出す
  if (message !== undefined || (sent !== undefined && map.isPending)) {
    return (
      <PassphraseForm
        message={map.isFetching ? "" : (message ?? "")}
        pending={map.isFetching}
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
  if (map.isPending) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-10 w-64" />
        <Skeleton className="aspect-video w-full desktop:w-2/3" />
      </div>
    );
  }
  if (map.isError) {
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
