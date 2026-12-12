import { useQuery } from "@tanstack/react-query";
import { errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { notifyQueryOptions, useUpdateNotifyMutation } from "../../queries/device";

type BadgeKind = "success" | "warning" | "default";

// 知らせの状態（ui.md の「受け取る・準備中・受けない」）を晴天のバッジにする。受けないの灰は、晴天の Badge の
// 通常（bg-muted）で示す（Badge に灰の種類が無いため。作業役の案（人の確認待ち、#293））
const badges: Record<string, { kind: BadgeKind; label: string }> = {
  on: { kind: "success", label: "受け取る" },
  preparing: { kind: "warning", label: "準備中" },
  off: { kind: "default", label: "受けない" },
};

// 受けない・準備中のときに添える理由の1行。文は作業役の案（人の確認待ち、#293）
const reasons: Record<string, string> = {
  disabled: "「できたら知らせる」をオフにしています。",
  not_permitted: "Androidの設定で、このアプリの知らせが許可されていません。",
  no_destination: "この端末では知らせを受けられません。Google Playの開発者サービスが要ります。",
  not_paired: "PCとつなぐと、知らせを受け取れます。",
  waiting_destination: "知らせの宛先を用意しています。",
  not_sent: "取り次ぎ役に送れていません。次に開いたときに送り直します。",
};

// Android の Java が page に置く入口（build/android の PushSettingsBridge）。Android の外（テストやブラウザ）には無い
type PushSettingsBridge = { openNotificationSettings: () => void };

function isPushSettingsBridge(value: unknown): value is PushSettingsBridge {
  return (
    typeof value === "object" &&
    value !== null &&
    "openNotificationSettings" in value &&
    typeof value.openNotificationSettings === "function"
  );
}

function pushSettingsBridge(): PushSettingsBridge | undefined {
  const value: unknown = Reflect.get(globalThis, "learningTreePush");
  return isPushSettingsBridge(value) ? value : undefined;
}

// 設定の「お知らせ」の区画の判断（#293）。スイッチの値と状態は中核が決め、ここでは見せ方だけを決める。
// 切り替えている間は、押した後の値をスイッチに出して押せなくする。中核は送れなくても誤りにせず準備中を返すので、
// 誤りは保管を読み書きできないときだけで、区画の上に示す
export function useNotifySection() {
  const notify = useQuery(notifyQueryOptions());
  const mutation = useUpdateNotifyMutation();

  const enabled = mutation.isPending ? mutation.variables.enabled : (notify.data?.enabled ?? true);
  const state = notify.data?.state ?? "";
  const reason = notify.data?.reason ?? "";
  const failure: ErrorText | undefined = mutation.isError ? errorMessage(mutation.error) : undefined;

  return {
    query: notify,
    enabled,
    pending: mutation.isPending,
    badge: badges[state],
    reasonText: reasons[reason],
    // 許可が無いときだけ、Android の設定を開くボタンを出す（人が決めた（2026-12-12、#293 の質問で答えた））
    canOpenSettings: reason === "not_permitted" && pushSettingsBridge() !== undefined,
    failure,
    toggle: (next: boolean) => {
      mutation.mutate({ enabled: next });
    },
    // 戻ってきたら Android の Java が許可を中核に渡し直し、中核の notify_changed で区画を読み直す
    openSettings: () => {
      pushSettingsBridge()?.openNotificationSettings();
    },
  };
}
