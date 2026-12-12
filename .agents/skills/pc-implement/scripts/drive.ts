// 起動済みの headless の Chrome を CDP で操り、PC アプリの画面を開いて steps の台本を順に流す。
// bindings は差し替えず、画面の呼び出しをそのまま中核へ届ける。--dialog-path を付けたときだけ、
// OS のダイアログの呼び出し（server モードでは 422 になる）を止めて、そのパスを選んだことにした答えを返す。
// 最後に、/wails/ への呼び出しと答えの状態、WebSocket の知らせ、console と例外を1行ずつ JSON で出す。
// node の標準（fetch・WebSocket・process）だけで動く。node 26 は .ts をそのまま動かす。
//
// 使い方: node drive.ts <url> <steps.ts> [--cdp-port <番号>] [--dialog-path <パス>]
// steps.ts は `export async function steps(tools: StepTools): Promise<void>` を書く。
// 相対のパス（steps.ts と shot の行き先）は、node を動かしたフォルダから数える。

// このリポジトリの直下には node の型（@types/node）が無いので、使う所だけをここで宣言する
type ArgOption = { type: "string"; default?: string };
type NodeProcess = {
  argv: string[];
  cwd: () => string;
  stdout: { write: (s: string) => boolean };
  getBuiltinModule: ((id: "node:fs") => { writeFileSync: (file: string, data: Uint8Array) => void }) &
    ((id: "node:path") => { resolve: (...paths: string[]) => string }) &
    ((id: "node:url") => { pathToFileURL: (file: string) => URL }) &
    ((id: "node:util") => {
      parseArgs: (config: { args: string[]; allowPositionals: boolean; options: Record<string, ArgOption> }) => {
        values: Record<string, string | undefined>;
        positionals: string[];
      };
    });
};
declare const process: NodeProcess;

type LogLine = unknown[];

// steps に渡す道具。CDP の答えと画面の値は形が決まらないので unknown で返す
export type StepTools = {
  send: (method: string, params?: Record<string, unknown>) => Promise<unknown>;
  ev: (expression: string) => Promise<unknown>;
  sleep: (ms: number) => Promise<void>;
  shot: (file: string) => Promise<void>;
  click: (label: string, selector?: string) => Promise<unknown>;
  text: () => Promise<unknown>;
  log: LogLine[];
};
type Steps = (tools: StepTools) => Promise<void>;

const fs = process.getBuiltinModule("node:fs");
const path = process.getBuiltinModule("node:path");
const url = process.getBuiltinModule("node:url");
const util = process.getBuiltinModule("node:util");

const defaultCdpPort = "9333";
// 窓の最小は 960×600。画像は 1280×800 でそろえる
const viewport = { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false };
const loadWaitMs = 3000;
const logSliceLength = 300;
const argvSkip = 2;
// Wails の runtime の呼び出しで、OS のダイアログを表す object の番号
const dialogsObject = 5;
const httpOk = 200;
const clickableSelector = "button,a,[role=button],[role=tab],[role=menuitem],label";
const usage = "使い方: node drive.ts <url> <steps.ts> [--cdp-port <番号>] [--dialog-path <パス>]";

// 形の決まらない値（CDP の1通・JSON）から、keys の順にたどった値を取る。途中で無ければ undefined
const at = (value: unknown, ...keys: string[]): unknown => {
  let v = value;
  for (const k of keys) {
    v = typeof v === "object" && v !== null ? (Reflect.get(v, k) as unknown) : undefined;
  }
  return v;
};
const str = (v: unknown): string => (typeof v === "string" ? v : "");
const cut = (v: unknown): string => (typeof v === "string" ? v : (JSON.stringify(v) ?? "")).slice(0, logSliceLength);
const isSteps = (v: unknown): v is Steps => typeof v === "function";
const parseJson = (s: string): unknown => {
  try {
    return JSON.parse(s) as unknown;
  } catch {
    return undefined;
  }
};

const { values, positionals } = util.parseArgs({
  args: process.argv.slice(argvSkip),
  allowPositionals: true,
  options: {
    "cdp-port": { type: "string", default: defaultCdpPort },
    "dialog-path": { type: "string" },
  },
});
const [pageUrl, stepsPath] = positionals;
if (pageUrl === undefined || stepsPath === undefined) {
  throw new Error(usage);
}
const cdpPort = values["cdp-port"] ?? defaultCdpPort;
const dialogPath = values["dialog-path"];
const steps = at(await import(url.pathToFileURL(path.resolve(process.cwd(), stepsPath)).href), "steps");
if (!isSteps(steps)) {
  throw new Error(`${stepsPath} が steps を export していない`);
}

const targets: unknown = await (await fetch(`http://127.0.0.1:${cdpPort}/json/list`)).json();
const pageTarget = (Array.isArray(targets) ? (targets as unknown[]) : []).find((t) => at(t, "type") === "page");
const debuggerUrl = str(at(pageTarget, "webSocketDebuggerUrl"));
if (debuggerUrl === "") {
  throw new Error("Chrome にページがない。--remote-debugging-port で起動したか確かめる");
}
const ws = new WebSocket(debuggerUrl);
await new Promise((resolve) => {
  ws.addEventListener("open", resolve);
});

let lastId = 0;
const pending = new Map<number, { resolve: (v: unknown) => void; reject: (e: Error) => void }>();
const log: LogLine[] = [];
const runtimeRequests = new Set<string>();

const send = (method: string, params: Record<string, unknown> = {}): Promise<unknown> =>
  new Promise((resolve, reject) => {
    lastId += 1;
    pending.set(lastId, { resolve, reject });
    ws.send(JSON.stringify({ id: lastId, method, params }));
  });

// 止めた /wails/runtime の呼び出しのうち、ダイアログだけに答えを返し、ほかはそのまま中核へ流す
const answerDialog = async (p: unknown): Promise<void> => {
  const requestId = at(p, "requestId");
  const body = str(at(p, "request", "postData"));
  if (at(parseJson(body), "object") !== dialogsObject) {
    await send("Fetch.continueRequest", { requestId });
    return;
  }
  log.push(["DIALOG", cut(body), dialogPath]);
  await send("Fetch.fulfillRequest", {
    requestId,
    responseCode: httpOk,
    responseHeaders: [{ name: "Content-Type", value: "application/json" }],
    body: btoa(String.fromCodePoint(...new TextEncoder().encode(JSON.stringify(dialogPath)))),
  });
};

const requestLine = (p: unknown): LogLine | null => {
  const reqUrl = str(at(p, "request", "url"));
  if (!reqUrl.includes("/wails/")) {
    return null;
  }
  runtimeRequests.add(str(at(p, "requestId")));
  return ["REQ", at(p, "request", "method"), reqUrl, cut(at(p, "request", "postData") ?? "")];
};

// CDP の知らせを、記録する行に変える。記録しないものは null
const toLogLine = (method: string, p: unknown): LogLine | null => {
  switch (method) {
    case "Runtime.exceptionThrown": {
      return ["EXC", cut(at(p, "exceptionDetails", "exception", "description") ?? at(p, "exceptionDetails", "text"))];
    }
    case "Runtime.consoleAPICalled": {
      const args = at(p, "args");
      const words = (Array.isArray(args) ? (args as unknown[]) : []).map((a) =>
        cut(at(a, "value") ?? at(a, "description")),
      );
      return [`CONSOLE.${str(at(p, "type"))}`, cut(words.join(" "))];
    }
    case "Network.requestWillBeSent": {
      return requestLine(p);
    }
    case "Network.responseReceived": {
      return runtimeRequests.has(str(at(p, "requestId")))
        ? ["RES", at(p, "response", "status"), at(p, "response", "url")]
        : null;
    }
    case "Network.webSocketCreated": {
      return ["WS.open", at(p, "url")];
    }
    case "Network.webSocketFrameReceived": {
      return ["WS.recv", cut(at(p, "response", "payloadData"))];
    }
    default: {
      return null;
    }
  }
};

// 送った命令への答えなら、待っている send を終わらせて true を返す
const settle = (m: unknown): boolean => {
  const id = at(m, "id");
  const waiting = typeof id === "number" ? pending.get(id) : undefined;
  if (waiting === undefined || typeof id !== "number") {
    return false;
  }
  pending.delete(id);
  const error = at(m, "error");
  if (error === undefined) {
    waiting.resolve(at(m, "result"));
  } else {
    waiting.reject(new Error(JSON.stringify(error)));
  }
  return true;
};

const onPaused = async (p: unknown): Promise<void> => {
  try {
    await answerDialog(p);
  } catch (error: unknown) {
    log.push(["DIALOG.error", cut(String(error))]);
  }
};

ws.addEventListener("message", (event: MessageEvent<string>) => {
  const m = parseJson(event.data);
  if (settle(m)) {
    return;
  }
  const method = str(at(m, "method"));
  if (method === "Fetch.requestPaused") {
    void onPaused(at(m, "params"));
    return;
  }
  const line = toLogLine(method, at(m, "params"));
  if (line !== null) {
    log.push(line);
  }
});

// 式を画面の中で評価し、値を返す。例外のときは { error } を返す
const ev = async (expression: string): Promise<unknown> => {
  const r = await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
  const exception = at(r, "exceptionDetails");
  if (exception !== undefined) {
    return { error: at(exception, "exception", "description") ?? at(exception, "text") };
  }
  return at(r, "result", "value");
};
const sleep = (ms: number): Promise<void> =>
  new Promise((resolve) => {
    setTimeout(resolve, ms);
  });
const shot = async (to: string): Promise<void> => {
  const r = await send("Page.captureScreenshot", { format: "png" });
  const file = path.resolve(process.cwd(), to);
  fs.writeFileSync(
    file,
    Uint8Array.from(atob(str(at(r, "data"))), (c) => c.codePointAt(0) ?? 0),
  );
  process.stdout.write(`SHOT ${file}\n`);
};
// 画面の文字を含む要素を探してクリックする。見つからなければ "notfound" を返す
const click = (label: string, selector = clickableSelector): Promise<unknown> =>
  ev(`(() => {
    const el = [...document.querySelectorAll(${JSON.stringify(selector)})]
      .find((e) => e.textContent.trim().includes(${JSON.stringify(label)}));
    if (!el) return "notfound";
    el.click();
    return "clicked:" + el.tagName + ":" + el.textContent.trim().slice(0, 40);
  })()`);
const text = (): Promise<unknown> => ev("document.body.innerText");

await send("Runtime.enable");
await send("Network.enable");
await send("Page.enable");
if (dialogPath !== undefined) {
  await send("Fetch.enable", { patterns: [{ urlPattern: "*/wails/runtime*", requestStage: "Request" }] });
}
await send("Emulation.setDeviceMetricsOverride", viewport);
await send("Page.navigate", { url: pageUrl });
await sleep(loadWaitMs);
try {
  await steps({ send, ev, sleep, shot, click, text, log });
} finally {
  for (const line of log) {
    process.stdout.write(`${JSON.stringify(line)}\n`);
  }
  ws.close();
}
