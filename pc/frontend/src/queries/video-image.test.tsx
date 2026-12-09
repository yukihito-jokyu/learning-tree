import { cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { queryWrapper } from "../screens/project/video-fakes";
import { useVideoImages } from "./video";

// 中核が持っている画像（動画の ID と種類から Base64）。無い画像は VIDEO_NOT_FOUND で断る
const stored = new Map<string, string>();
const asked: unknown[] = [];

vi.mock("../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", () => ({
  VideoService: {
    GetImage: (request: { videoId: string; kind: string }) => {
      asked.push(request);
      const jpeg = stored.get(`${request.videoId}:${request.kind}`);
      return jpeg === undefined ? Promise.reject(new Error("VIDEO_NOT_FOUND")) : Promise.resolve({ jpeg });
    },
  },
}));

beforeEach(() => {
  stored.clear();
  asked.length = 0;
});
afterEach(cleanup);

// 派生の切り出し点の時刻
const cutMs = 1000;

// 動画と種類の組（「r:start」）ごとに、フックが返す画像の住所を引く
function imagesOf(imageOf: (videoId: string, kind: "start" | "cut") => string | null, keys: string[]) {
  return Object.fromEntries(
    keys.map((key) => {
      const [videoId = "", kind] = key.split(":");
      return [key, imageOf(videoId, kind === "cut" ? "cut" : "start")];
    }),
  );
}

type ImagesCase = {
  name: string;
  videos: VideoResponse[];
  stored: Record<string, string>;
  wantAsked: Array<{ videoId: string; kind: string }>;
  want: Record<string, string | null>;
};

function video(id: string, startImage: string | null, cutImage: string | null): VideoResponse {
  return {
    id,
    parentVideoId: cutImage === null ? null : "r",
    cutTimeMs: cutImage === null ? null : cutMs,
    term: cutImage === null ? null : "EOF",
    title: id,
    state: "ready",
    durationMs: 60_000,
    needsCutCheck: false,
    watched: [],
    failed: false,
    revision: 0,
    collapsed: false,
    startImage,
    cutImage,
    contentRevision: 1,
    embedUrl: null,
  };
}

describe("useVideoImages", () => {
  it.each<ImagesCase>([
    {
      name: "持っている画像だけを読み、data: の住所にして返す",
      videos: [video("r", "start-1.jpg", null), video("c", "start-1.jpg", "cut-r-1-1000.jpg")],
      stored: { "r:start": "UlNUQVJU", "c:start": "Q1NUQVJU", "c:cut": "Q0NVVA==" },
      wantAsked: [
        { videoId: "r", kind: "start" },
        { videoId: "c", kind: "start" },
        { videoId: "c", kind: "cut" },
      ],
      want: {
        "r:start": "data:image/jpeg;base64,UlNUQVJU",
        "r:cut": null,
        "c:start": "data:image/jpeg;base64,Q1NUQVJU",
        "c:cut": "data:image/jpeg;base64,Q0NVVA==",
      },
    },
    {
      name: "名前が null の画像（まだ撮っていない・作成中）は読まずに null",
      videos: [video("m", null, null)],
      stored: {},
      wantAsked: [],
      want: { "m:start": null, "m:cut": null },
    },
    {
      name: "中核が無いと答えた画像は null（画像の場所に題を出す）",
      videos: [video("r", "start-1.jpg", null)],
      stored: {},
      wantAsked: [{ videoId: "r", kind: "start" }],
      want: { "r:start": null },
    },
  ])("$name", async ({ videos, stored: answers, wantAsked, want }) => {
    for (const [key, jpeg] of Object.entries(answers)) {
      stored.set(key, jpeg);
    }
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVideoImages(videos), { wrapper });

    await waitFor(() => {
      expect(asked).toHaveLength(wantAsked.length);
    });
    await waitFor(() => {
      expect(imagesOf(result.current, Object.keys(want))).toEqual(want);
    });
    expect(asked).toEqual(wantAsked);
  });

  it("画像の名前が変わったら（付け替え・手直しの後）読み直し、同じ名前の間は読み直さない", async () => {
    stored.set("r:start", "MQ==");
    const { wrapper } = queryWrapper();
    const { result, rerender } = renderHook(({ videos }) => useVideoImages(videos), {
      wrapper,
      initialProps: { videos: [video("r", "start-1.jpg", null)] },
    });
    await waitFor(() => {
      expect(result.current("r", "start")).toBe("data:image/jpeg;base64,MQ==");
    });

    rerender({ videos: [video("r", "start-1.jpg", null)] });
    stored.set("r:start", "Mg==");
    rerender({ videos: [video("r", "start-2.jpg", null)] });

    await waitFor(() => {
      expect(result.current("r", "start")).toBe("data:image/jpeg;base64,Mg==");
    });
    // 初めの名前と変わった後の名前の、2回だけ読む
    expect(asked).toEqual([
      { videoId: "r", kind: "start" },
      { videoId: "r", kind: "start" },
    ]);
  });
});
