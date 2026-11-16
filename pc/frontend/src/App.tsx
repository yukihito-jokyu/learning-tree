import { StatusLabel } from "@lt/ui";
import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import { CoreService } from "../bindings/learningtree/pc";
import { Voice } from "./Voice";
import type { Status } from "../bindings/learningtree/pc/internal/core/models";

// 基盤の検証の画面：左のメニューで「状態」と「声」を切り替える。
export function App() {
  const [view, setView] = useState<"status" | "voice">("status");
  return (
    <div className="layout">
      <nav className="nav" aria-label="メニュー">
        <button type="button" aria-current={view === "status" ? "page" : undefined} onClick={() => setView("status")}>
          状態
        </button>
        <button type="button" aria-current={view === "voice" ? "page" : undefined} onClick={() => setView("voice")}>
          声
        </button>
      </nav>
      <main className="screen">{view === "status" ? <StatusView /> : <Voice />}</main>
    </div>
  );
}

// 中核の状態を読み、変わったら知らせ（IF019）で描き直す。
function StatusView() {
  const [s, setS] = useState<Status | null>(null);
  useEffect(() => {
    void CoreService.Status().then(setS);
    return Events.On("status", (e) => setS(e.data as Status));
  }, []);
  if (!s) return <p>読み込み中…</p>;
  const relayLabel = { connected: "done", connecting: "running" } as const;
  return (
    <>
      <h1 className="title">学習ツリー（検証）</h1>
      <table>
        <tbody>
          <Row k="データのフォルダ" v={s.dataDir} />
          <Row k="記録の版" v={String(s.schemaVersion)} />
          <Row k="motion-deck" v={s.motionDeck} />
          <Row k="local-tts" v={s.localTts} />
          <Row k="勧めるエンジン" v={`${s.tts.recommended.engine}（${s.tts.recommended.reason}）`} />
          <Row k="受け口" v={s.loopbackUrl} />
          <tr>
            <th>接続の部品</th>
            <td>
              <StatusLabel status={s.agentsReady ? "done" : s.agentsError ? "failed" : "running"} /> {s.agentsError}
            </td>
          </tr>
          <tr>
            <th>取り次ぎ役</th>
            <td>
              <StatusLabel status={relayLabel[s.relay as keyof typeof relayLabel] ?? "failed"} />{" "}
              {relayText(s.relay, s.relayReason)} <span className="muted">{s.relayError}</span>
            </td>
          </tr>
        </tbody>
      </table>
      {s.relay === "connected" && <PairPanel />}
      <h2 className="heading">このPCの道具</h2>
      <ul>
        {(s.prereq ?? []).map((p) => (
          <li key={p.name}>
            <StatusLabel status={p.ok ? "done" : "failed"} /> {p.name}{" "}
            <span className="muted">{p.ok ? p.detail : p.hint}</span>
          </li>
        ))}
      </ul>
    </>
  );
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <tr>
      <th>{k}</th>
      <td>{v}</td>
    </tr>
  );
}

const PAIR_ERRORS: Record<string, string> = {
  DEVICE_LIMIT: "つなげるスマホは 5 台までです。",
  RELAY_OFFLINE: "取り次ぎ役につながっていません。",
};

// スマホをつなぐ 6 けたのコードを作り、期限まで出す（IF027）。
function PairPanel() {
  const [code, setCode] = useState<{ code: string; expiresAt: number; error: string } | null>(null);
  const issue = () => void CoreService.IssuePairingCode().then(setCode);
  return (
    <section aria-labelledby="pair-h">
      <h2 id="pair-h" className="heading">
        スマホをつなぐ
      </h2>
      {code?.code ? (
        <p>
          スマホアプリで次のコードを入れてください: <strong className="code">{code.code}</strong>（
          {new Date(code.expiresAt).toLocaleTimeString("ja-JP")} まで）
        </p>
      ) : (
        code?.error && <p role="alert">{PAIR_ERRORS[code.error] ?? code.error}</p>
      )}
      <button type="button" onClick={issue}>
        {code?.code ? "作り直す" : "コードを作る"}
      </button>
    </section>
  );
}

/** 取り次ぎ役との接続の状態（ST008）と理由を、画面の文にする（RC014 の文を含む）。 */
function relayText(state: string, reason: string): string {
  if (state === "connected") return "つながっている";
  if (state === "connecting") return "つないでいる";
  switch (reason) {
    case "not_deployed":
      return "まだ配備していません。配備の命令（pc deploy）を実行してください";
    case "unauthorized":
      return "取り次ぎ役の鍵が合いません。配備の命令を実行し直してください";
    case "lost":
      return "接続が切れました。つなぎ直します";
    default:
      return "つながりません。つなぎ直します";
  }
}
