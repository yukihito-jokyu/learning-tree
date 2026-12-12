import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { markDeviceRejected } from "./device-rejected";
import { errorCode } from "./error-messages";
import { deviceKeys } from "./queries/device";

// 中核が鍵を消した（取り次ぎ役が鍵を断った UNAUTHORIZED）か、鍵がもう無い（DEVICE_NOT_PAIRED）ことを示すコード
const unpairedCodes: ReadonlySet<string> = new Set(["UNAUTHORIZED", "DEVICE_NOT_PAIRED"]);

// 画面の QueryClient。中核は同じ端末の中なので、取得の失敗は繰り返さない。
// どの画面の読み込みや操作でも、鍵を断られたら中核は鍵を消す（mobile-implement の rules 3）ので、つないでいるかと
// お知らせの区画を読み直す。設定の画面を開いたままでも「つながっています」を残さない（#318）
export function createQueryClient(): QueryClient {
  // QueryClient を作る前に読み直しの関数を渡すので、作った後の値を入れる箱を使う
  const client: { current?: QueryClient } = {};
  const onError = (error: unknown) => {
    const code = errorCode(error);
    // 鍵を断られたことは、設定の「PC」の区画の帯のために覚える（人が決めた（2026-12-12、#318 の質問で答えた））
    if (code === "UNAUTHORIZED") {
      markDeviceRejected();
    }
    if (code !== undefined && unpairedCodes.has(code)) {
      void client.current?.invalidateQueries({ queryKey: deviceKeys.all });
    }
  };
  client.current = new QueryClient({
    queryCache: new QueryCache({ onError }),
    mutationCache: new MutationCache({ onError }),
    defaultOptions: { queries: { retry: false } },
  });
  return client.current;
}
