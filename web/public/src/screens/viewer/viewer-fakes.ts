import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";

// 公開ページのフックのテストで使う、手書きの差し替え。fetch の代わりに置き、送った本文を順に残して、決めた答えを順に返す。
// テストのファイルが vi.stubGlobal("fetch", fakeFetch) で置く

// 送った先と Content-Type と本文の記録（取り次ぎ役は application/json でない要求を断るので、見出しも残す）
export const sentRequests: Array<{ url: string; contentType: string | null; body: unknown }> = [];

// 次に返す答え。status と本文。hold は答えを止めたままにする（送っている間を見るため）
type Answer = { status: number; body: unknown } | "hold";
const answers: Answer[] = [];
// 止めた答えを返す関数
let release: (() => void) | undefined;

export const mapBody = {
  map: {
    name: "Go",
    videos: [
      {
        id: "11111111-2222-4333-8444-000000000001",
        title: "第3回 io",
        parent_video_id: null,
        cut_time_ms: null,
        term: null,
        duration_ms: 600_000,
        youtube_video_id: "abcdefghijk",
        start_image_hash: null,
        cut_image_hash: null,
      },
    ],
  },
};

export function answerWith(...next: Answer[]) {
  answers.push(...next);
}

// 止めた答えを、次に積んだ答えで返す
export function releaseHeld() {
  release?.();
}

export function resetFakes() {
  sentRequests.length = 0;
  answers.length = 0;
  release = undefined;
}

function respond(answer: Exclude<Answer, "hold">): Response {
  return new Response(JSON.stringify(answer.body), {
    status: answer.status,
    headers: { "Content-Type": "application/json" },
  });
}

// 積んだ答えが尽きたら 500 を返す
const noAnswer = { status: 500, body: {} };

function nextAnswer(): Answer {
  return answers.shift() ?? noAnswer;
}

export function fakeFetch(url: string, init: RequestInit = {}): Promise<Response> {
  sentRequests.push({
    url,
    contentType: new Headers(init.headers).get("Content-Type"),
    body: typeof init.body === "string" ? JSON.parse(init.body) : undefined,
  });
  const answer = nextAnswer();
  if (answer !== "hold") {
    return Promise.resolve(respond(answer));
  }
  return new Promise((resolve) => {
    release = () => {
      const held = nextAnswer();
      resolve(respond(held === "hold" ? noAnswer : held));
    };
  });
}

// 取得を1回だけにした QueryClient で包む
export function queryWrapper() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return createElement(QueryClientProvider, { client }, children);
  }
  return { client, wrapper };
}
