// 設定 › 声：エンジンと声を選び、録音から声を登録する（Claude Design の「設定 › 声」）。
// 録音は MediaRecorder で取り、base64 にして中核へ渡す。声の処理はこの PC の中だけで行う。
import { StatusLabel } from "@lt/ui";
import { useCallback, useEffect, useRef, useState } from "react";
import { VoiceService } from "../bindings/learningtree/pc";
import type { VoicePage } from "../bindings/learningtree/pc/internal/core/models";
import type { Selection } from "../bindings/learningtree/pc/internal/tts/models";

const SAMPLE =
  "今日は新しいプロジェクトの進め方についてお話しします。まず現状の課題を整理して、そのあとで具体的な手順を三つご紹介します。";
const ENGINES = [
  { id: "voxcpm2", label: "VoxCPM2", note: "声がよく似ます。動かしている間はメモリを約14GB使います。", clone: true },
  { id: "omnivoice", label: "OmniVoice", note: "メモリの少ないPC向けです。約4GB使います。", clone: true },
  {
    id: "voicevox",
    label: "VOICEVOX",
    note: "用意されたキャラクターの声を使います。録音からは作れません。",
    clone: false,
  },
];
const NAME = /^[A-Za-z0-9_-]{1,40}$/;

function play(b64: string | null) {
  if (!b64) return;
  const bin = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
  const url = URL.createObjectURL(new Blob([bin], { type: "audio/wav" }));
  const a = new Audio(url);
  a.addEventListener("ended", () => URL.revokeObjectURL(url));
  void a.play();
}

async function toBase64(b: Blob): Promise<string> {
  const buf = new Uint8Array(await b.arrayBuffer());
  let s = "";
  for (let i = 0; i < buf.length; i += 0x8000) s += String.fromCharCode(...buf.subarray(i, i + 0x8000));
  return btoa(s);
}

function extOf(type: string, name = ""): string {
  const m = /\.([a-z0-9]+)$/i.exec(name);
  if (m) return m[1].toLowerCase();
  if (type.includes("webm")) return "webm";
  if (type.includes("mp4") || type.includes("aac")) return "mp4";
  if (type.includes("ogg")) return "ogg";
  if (type.includes("wav")) return "wav";
  return "webm";
}

export function Voice() {
  const [page, setPage] = useState<VoicePage | null>(null);
  const [sel, setSel] = useState<Selection | null>(null);
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");
  const load = useCallback(
    () =>
      VoiceService.Page().then((p) => {
        setPage(p);
        setSel(p.selection);
      }),
    [],
  );
  useEffect(() => {
    void load();
  }, [load]);

  if (!page || !sel) return <p>読み込み中…</p>;
  const canClone = page.recommended.clone;
  const ready = (id: string) =>
    id === "voicevox" ? !!page.voicevoxVersion : !!page.engines?.find((e) => e.engine === id && e.installed && e.model);
  const save = async (next: Selection) => {
    setSel(next);
    try {
      await VoiceService.Save(next);
      setMsg("保存しました");
    } catch (e) {
      setMsg(String(e));
    }
  };
  const tryVoice = async (s: Selection, label: string) => {
    setBusy(label + " で読んでいます（初めはエンジンの起動に時間がかかります）");
    try {
      play(await VoiceService.Try("こんにちは。この声で動画のナレーションを読みます。", s));
      setMsg("");
    } catch (e) {
      setMsg(String(e));
    } finally {
      setBusy("");
    }
  };

  return (
    <div className="stack">
      <h1 className="title">声</h1>
      <div className={canClone ? "banner ok" : "banner warn"} role="status">
        <StatusLabel status={canClone ? "done" : "waiting"} />
        <span>
          <b>{canClone ? "このPCは、録音から声を作れます" : "このPCでは、録音から声を作れません"}</b>
          <br />
          {page.recommended.reason}。おすすめは {page.recommended.engine} です。（{page.spec.cpu || page.spec.os}
          ・メモリ {page.spec.memoryGiB.toFixed(0)}GB
          {page.spec.gpu ? `・${page.spec.gpu} ${page.spec.vramGiB.toFixed(0)}GB` : ""}）
        </span>
      </div>
      {page.error && <p className="error">local-tts を使えません: {page.error}</p>}
      {busy && <p role="status">{busy}</p>}
      {msg && <p role="status">{msg}</p>}

      <section className="panel" aria-labelledby="eng">
        <h2 id="eng" className="heading">
          使うエンジン
        </h2>
        {ENGINES.map((e) => {
          const disabled = e.clone && !canClone;
          return (
            <label key={e.id} className="row">
              <input
                type="radio"
                name="engine"
                checked={sel.engine === e.id}
                disabled={disabled}
                onChange={() => void save({ ...sel, engine: e.id })}
              />
              <span className="grow">
                <b>
                  {e.label}
                  {e.id === page.recommended.engine ? "（おすすめ）" : ""}
                </b>
                <br />
                <span className="muted">{disabled ? "このPCでは使えません。" : e.note}</span>
              </span>
              <StatusLabel status={ready(e.id) ? "done" : "waiting"} />
            </label>
          );
        })}
        {sel.engine === "voicevox" &&
          (page.voicevoxVersion ? (
            <div className="row">
              <label>
                話者{" "}
                <select value={sel.speaker} onChange={(ev) => void save({ ...sel, speaker: Number(ev.target.value) })}>
                  {(page.voicevoxSpeakers ?? []).map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.character}（{s.style}）
                    </option>
                  ))}
                </select>
              </label>
              <button type="button" onClick={() => void tryVoice(sel, "VOICEVOX")}>
                試しに聞く
              </button>
              <span className="muted">
                動画の説明に「{page.voicevoxSpeakers?.find((s) => s.id === sel.speaker)?.credit ?? "VOICEVOX:…"}
                」を入れます。
              </span>
            </div>
          ) : (
            <div className="row">
              <span className="grow">
                VOICEVOX が {sel.voicevoxUrl} で起動していません。起動してから確かめ直してください。
              </span>
              <button type="button" onClick={() => void load()}>
                確かめ直す
              </button>
            </div>
          ))}
      </section>

      <section className="panel" aria-labelledby="voices">
        <h2 id="voices" className="heading">
          録音から作った声
        </h2>
        {(page.voices ?? []).map((v) => (
          <div key={v.name} className="row">
            <span className="grow">
              <b>{v.name}</b> {sel.voice === v.name && <span className="badge">既定</span>}
              <br />
              <span className="muted">
                {v.seconds}秒・{v.transcript.slice(0, 40)}
              </span>
            </span>
            <button
              type="button"
              disabled={!canClone || !!busy}
              onClick={() =>
                void tryVoice(
                  { ...sel, engine: sel.engine === "voicevox" ? page.recommended.engine : sel.engine, voice: v.name },
                  v.name,
                )
              }
            >
              聞く
            </button>
            {sel.voice !== v.name && (
              <button type="button" disabled={!canClone} onClick={() => void save({ ...sel, voice: v.name })}>
                既定にする
              </button>
            )}
          </div>
        ))}
      </section>

      {canClone && <Clone existing={(page.voices ?? []).map((v) => v.name)} onDone={load} />}
    </div>
  );
}

function Clone({ existing, onDone }: { existing: string[]; onDone: () => Promise<void> }) {
  const [rec, setRec] = useState<{ blob: Blob; ext: string; seconds: number } | null>(null);
  const [recErr, setRecErr] = useState("");
  // 録音かファイルを中核で WAV にして、長さ（5〜30 秒）を確かめる。
  const accept = async (blob: Blob, ext: string) => {
    setRecErr("");
    setRec(null);
    try {
      const seconds = await VoiceService.CheckRecording(await toBase64(blob), ext);
      setRec({ blob, ext, seconds });
    } catch (e) {
      setRecErr(String(e));
    }
  };
  const [recording, setRecording] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [text, setText] = useState("");
  const [name, setName] = useState("");
  const [consent, setConsent] = useState(false);
  const [state, setState] = useState<"form" | "creating" | "created">("form");
  const [err, setErr] = useState("");
  const [sample, setSample] = useState<string | null>(null);
  const mr = useRef<MediaRecorder | null>(null);
  const timer = useRef<number | undefined>(undefined);

  useEffect(() => () => window.clearInterval(timer.current), []);

  const start = async () => {
    setErr("");
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const r = new MediaRecorder(stream);
      const chunks: Blob[] = [];
      const t0 = Date.now();
      r.addEventListener("dataavailable", (e) => chunks.push(e.data));
      r.addEventListener("stop", () => {
        stream.getTracks().forEach((t) => t.stop());
        window.clearInterval(timer.current);
        setRecording(false);
        void accept(new Blob(chunks, { type: r.mimeType }), extOf(r.mimeType));
      });
      r.start();
      mr.current = r;
      setRecording(true);
      setElapsed(0);
      timer.current = window.setInterval(() => {
        const s = Math.floor((Date.now() - t0) / 1000);
        setElapsed(s);
        if (s >= 30) r.stop(); // 30 秒で止める
      }, 250);
    } catch (e) {
      setErr("マイクを使えません: " + String(e) + "。ファイルを選んでください。");
    }
  };
  const pick = (f: File | undefined) => {
    if (f) void accept(f, extOf(f.type, f.name));
  };
  const nameOk = NAME.test(name) && !existing.includes(name);
  const recOk = !!rec;
  const missing = [
    !recOk && "録音",
    !text.trim() && "話した内容",
    !nameOk && "声の名前",
    !consent && "許可の確認",
  ].filter(Boolean);
  const create = async () => {
    if (!rec) return;
    setState("creating");
    setErr("");
    try {
      const r = await VoiceService.Add({
        name,
        transcript: text,
        recording: await toBase64(rec.blob),
        ext: rec.ext,
        consent,
      });
      setSample(r.sample);
      setState("created");
      await onDone();
    } catch (e) {
      setErr(String(e));
      setState("form");
    }
  };

  return (
    <section className="panel" aria-labelledby="clone">
      <h2 id="clone" className="heading">
        録音から声を作る
      </h2>
      <p className="muted">
        自分の声か、本人の許可を得た声だけを登録できます。静かな場所で、ほかの人の声や音楽が入らないように 5〜30
        秒話してください。録音はこのPCの中だけで使います。
      </p>
      {err && <p className="error">{err}</p>}
      {state === "form" && (
        <>
          <div className="sample">
            <b>読み上げる文の例</b>
            <p>{SAMPLE}</p>
            <button type="button" onClick={() => setText(SAMPLE)}>
              この文を「話した内容」に入れる
            </button>
          </div>
          <div className="row">
            {recording ? (
              <>
                <span role="status">録音中 0:{String(elapsed).padStart(2, "0")} / 0:30</span>
                <button type="button" onClick={() => mr.current?.stop()}>
                  止める
                </button>
              </>
            ) : (
              <>
                <button type="button" onClick={() => void start()}>
                  録音する
                </button>
                <label className="file">
                  ファイルを選ぶ
                  <input type="file" accept="audio/*" onChange={(e) => pick(e.target.files?.[0])} />
                </label>
                {rec && <span>録音 {rec.seconds.toFixed(1)}秒</span>}
                {recErr && <span className="error">{recErr}</span>}
              </>
            )}
          </div>
          <label className="field">
            話した内容
            <textarea rows={3} value={text} onChange={(e) => setText(e.target.value)} />
          </label>
          <label className="field">
            声の名前（英数字・-・_ で 40 文字まで）
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="例:my-voice" />
          </label>
          <label className="row">
            <input type="checkbox" checked={consent} onChange={(e) => setConsent(e.target.checked)} />
            この録音は自分の声か、本人から使う許可を得た声です
          </label>
          <div className="row">
            <button type="button" className="primary" disabled={missing.length > 0} onClick={() => void create()}>
              声を作る
            </button>
            <span className="muted">
              {missing.length ? `あと ${missing.join("・")} が要ります` : "約1分かかります"}
            </span>
          </div>
        </>
      )}
      {state === "creating" && <p role="status">声「{name}」を作っています。確認の文を読ませています（約1分）。</p>}
      {state === "created" && (
        <div className="row">
          <StatusLabel status="done" /> 声「{name}」を作りました
          <button type="button" onClick={() => play(sample)}>
            確認の文を聞く
          </button>
          <button
            type="button"
            onClick={() => {
              setState("form");
              setRec(null);
              setText("");
              setName("");
              setConsent(false);
            }}
          >
            別の声を作る
          </button>
        </div>
      )}
    </section>
  );
}
