import { MutationCache, QueryCache, QueryClient, hashKey } from "@tanstack/react-query";
import { markDeviceRejected } from "./device-rejected";
import { errorCode } from "./error-messages";
import { deviceKeys, deviceQueryOptions } from "./queries/device";

// 中核が鍵を消した（取り次ぎ役が鍵を断った UNAUTHORIZED）か、鍵がもう無い（DEVICE_NOT_PAIRED）ことを示すコード
const unpairedCodes: ReadonlySet<string> = new Set(["UNAUTHORIZED", "DEVICE_NOT_PAIRED"]);

// つないでいるか（deviceKeys.detail）が、つないである から つないでいない に替わったら、鍵を断られたことを覚える。
// 中核が鍵を消すのは、断られたときと、このスマホを外したときだけ。スイッチの切り替えと起動のときの知らせの登録では、
// 断られても中核は誤りを返さないので、読み直した値の替わり目で見る（#318）。起動のときの値は main.tsx が先に読んでおく。
// このスマホを外したときは、画面が問い合わせを全て空にしてから読み直し（useUnpairDeviceMutation の resetQueries）、
// 外せたら印も消す（use-device-unpair.ts）ので、帯は出ない
function watchPairedDrop(queryClient: QueryClient): void {
  const detailHash = hashKey(deviceKeys.detail());
  let lastPaired: boolean | undefined;
  queryClient.getQueryCache().subscribe((event) => {
    // 読み終えたとき（success）と、問い合わせを空にしたとき（setState）だけを見る。読み込み中と、保管から消えた後は
    // 前の値を残す（起動のときに読んだ「つないである」を、後で設定を開いて読み直すまで覚えておくため）
    if (
      event.query.queryHash !== detailHash ||
      event.type !== "updated" ||
      (event.action.type !== "success" && event.action.type !== "setState")
    ) {
      return;
    }
    const data: unknown = event.query.state.data;
    const paired = typeof data === "object" && data !== null && "paired" in data ? data.paired === true : undefined;
    if (lastPaired === true && paired === false) {
      markDeviceRejected();
    }
    lastPaired = paired;
  });
}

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
  watchPairedDrop(client.current);
  return client.current;
}

// 起動のときに、つないでいるかを読んで保管に置く（watchPairedDrop の替わり目の前の値）。読めなくても起動は続ける
export async function readDeviceOnStart(queryClient: QueryClient): Promise<void> {
  try {
    await queryClient.query(deviceQueryOptions());
  } catch {
    // 読めないときは、設定を開いたときにもう一度読む
  }
}
