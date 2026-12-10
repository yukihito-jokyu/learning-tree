import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { ErrorText } from "../../error-messages";
import { errorMessage, passphraseMessage } from "../../error-messages";
import { mapQueryOptions } from "../../queries/map";
import type { MapResponse } from "../../schemas/map";

// 公開ページに出すもの。passphrase の message は欄の下の文（空なら出さない）、pending は答えを待っている間
export type ViewerMapView =
  | { kind: "loading" }
  | { kind: "passphrase"; message: string; pending: boolean }
  | { kind: "error"; text: ErrorText }
  | { kind: "map"; map: MapResponse["map"] };

// プロジェクトの公開ページの判断（設計書「公開ページ（トップ・合言葉・動画とマップ）」）。最初は合言葉なしでマップを取り、
// 合言葉が要る・違う・止めているときは合言葉の入力を出す。送った合言葉は画面の状態にだけ持ち、端末にも住所にも置かない。
// 合言葉を送っている間も入力の箱を出したままにし（読み込み中に替えない）、誤りの文は空に戻す
export function useViewerMap(slug: string) {
  // 送った合言葉。まだ送っていなければ undefined（合言葉なしで取る）
  const [sent, setSent] = useState<string | undefined>();
  // 合言葉の答えを待っている間か。送ったときに立て、「もう一度試す」で下ろす。合言葉と関わりの無い失敗（FAILED など）から
  // やり直す間は、合言葉の入力ではなく読み込み中を出すため（人が決めた（2026-12-10、PR #267 の質問で答えた）。PR #267 の2回目の見直しの指摘7で直した）
  const [asking, setAsking] = useState(false);
  const map = useQuery(mapQueryOptions(slug, sent ?? ""));
  const message = map.isError ? passphraseMessage(map.error) : undefined;

  const submit = (passphrase: string) => {
    setAsking(true);
    // 同じ合言葉を送り直すときは、キーが同じなので読み直す
    if (passphrase === sent) {
      void map.refetch();
      return;
    }
    setSent(passphrase);
  };
  const retry = () => {
    setAsking(false);
    void map.refetch();
  };

  const view = ((): ViewerMapView => {
    // 合言葉の答えを待っている間（送った合言葉での初めての読み込み中か、間違えた後の読み直し中）も、合言葉の入力を出す
    if (message !== undefined || (asking && map.isPending)) {
      return { kind: "passphrase", message: map.isFetching ? "" : (message ?? ""), pending: map.isFetching };
    }
    if (map.isPending) {
      return { kind: "loading" };
    }
    if (map.isError) {
      return { kind: "error", text: errorMessage(map.error) };
    }
    return { kind: "map", map: map.data.map };
  })();
  return { view, submit, retry };
}
