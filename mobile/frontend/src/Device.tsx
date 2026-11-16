// スマホをコードでつなぎ、PC へ確かめを送り、知らせ（FCM）の状態を出す試しの画面（IF031・IF033・IF034・U027）。
// 鍵は Go（PhoneService）が端末の暗号化した保管に置き、画面には渡さない。
import { Events } from "@wailsio/runtime";
import { useCallback, useEffect, useState } from "react";
import { PhoneService } from "../bindings/learningtree/mobile";
import type { Result, Status } from "../bindings/learningtree/mobile/models";
import { say } from "./messages";

const PUSH: Record<string, string> = {
  registered: "受け取る（取り次ぎ役に届け先を置いた）",
  waiting: "準備中（Firebase の届け先を待っている）",
  unsupported: "この端末では受けない",
};

export function Device() {
  const [st, setSt] = useState<Status | null>(null);
  const [code, setCode] = useState("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);

  const refresh = useCallback(async () => setSt(await PhoneService.Status()), []);

  useEffect(() => {
    void (async () => setSt(await PhoneService.Status()))();
    // Go が取り次ぎ役に届け先を置いたら知らせる。
    return Events.On("push:status", (e: { data: Result }) => {
      setNote(e.data.ok ? "知らせを受けるようにしました。" : `知らせの登録: ${say(e.data.code)}`);
      void refresh();
    });
  }, [refresh]);

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    try {
      await fn();
    } finally {
      setBusy(false);
    }
  };

  const pair = () =>
    run(async () => {
      setNote("つないでいます…");
      const r = await PhoneService.Pair(code);
      setNote(r.ok ? "つなぎました。" : say(r.code));
      if (r.ok) setCode("");
      await refresh();
    });

  const check = () =>
    run(async () => {
      const r = await PhoneService.Check();
      setNote(r.ok ? `PC が答えました（往復 ${r.ms} ミリ秒）。` : say(r.code));
    });

  const forget = () =>
    run(async () => {
      const r = await PhoneService.Forget();
      setNote(
        r.ok
          ? "このスマホを外しました。"
          : `このスマホの鍵を消しました。PC がつながっていなかったので、PC の一覧からも外してください（${say(r.code)}）`,
      );
      await refresh();
    });

  if (!st) return null;
  return (
    <section aria-labelledby="device-h">
      <h2 id="device-h">PC とのつながり</h2>
      {!st.paired ? (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void pair();
          }}
        >
          <label>
            PC に出ている 6 けたのコード
            <input
              inputMode="numeric"
              autoComplete="one-time-code"
              pattern="[0-9]{6}"
              maxLength={6}
              value={code}
              onChange={(e) => setCode(e.target.value.replaceAll(/\D/g, ""))}
            />
          </label>
          <button type="submit" disabled={busy || code.length !== 6}>
            つなぐ
          </button>
        </form>
      ) : (
        <>
          <p>
            つないだ日時:{" "}
            <span data-testid="paired-at">
              {st.paired_at ? new Date(st.paired_at).toLocaleString("ja-JP") : "不明"}
            </span>
            <br />
            このスマホの名前: {st.device_name}
            <br />
            知らせ: {PUSH[st.push] ?? st.push}
          </p>
          <button type="button" disabled={busy} onClick={() => void check()}>
            PC に確かめる
          </button>{" "}
          <button type="button" disabled={busy} onClick={() => void forget()}>
            このスマホの鍵を消す
          </button>
        </>
      )}
      <p role="status">{note}</p>
    </section>
  );
}
