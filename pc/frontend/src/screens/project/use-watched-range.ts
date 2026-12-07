import { useCallback, useRef, useState } from "react";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useUpdateWatchedRangeMutation } from "../../queries/watched-range";
import { formatPlayTime } from "./use-video-player";

// 動画の中の再生した範囲（ミリ秒）。終わりは始まりより後
export type WatchedSpan = { startMs: number; endMs: number };

// どの動画の範囲か
type VideoSpan = WatchedSpan & { videoId: string };

// 再生の枠は再生中に0.5秒ごとに位置を送る。前の位置からこの長さまでの進みは、続けて見ていたとみなす（2回分の抜けを許す）
const maxStepMs = 1500;
// 再生した範囲を送る間隔（設計書の「動画を再生し再生した範囲を記録する」の4）
const sendEveryMs = 5000;

// 範囲を始まりの順に並べ、重なるものと隣り合うものを1つにまとめる（中核の WatchedRange.Merge と同じまとめ方）
export function mergeSpans(spans: readonly WatchedSpan[]): WatchedSpan[] {
  const sorted = spans.toSorted((a, b) => a.startMs - b.startMs);
  const merged: WatchedSpan[] = [];
  for (const span of sorted) {
    const last = merged.at(-1);
    if (last !== undefined && span.startMs <= last.endMs) {
      merged[merged.length - 1] = { startMs: last.startMs, endMs: Math.max(last.endMs, span.endMs) };
    } else {
      merged.push({ startMs: span.startMs, endMs: span.endMs });
    }
  }
  return merged;
}

// 再生の枠から届いた位置を、記録に書ける値にする。枠の中は作成の AI が書いた HTML なので、0 以上で動画の長さ以下の
// 有限の数だけを使い、整数のミリ秒に丸める。使えなければ null
function trustedMs(ms: number, durationMs: number): number | null {
  if (!Number.isFinite(ms) || !Number.isFinite(durationMs) || ms < 0 || ms > durationMs) {
    return null;
  }
  return Math.round(ms);
}

// 今の範囲の続きなら、at まで伸ばした範囲を返す。別の動画か、戻ったか、飛んだ（移動）なら null
function continued(current: VideoSpan | null, videoId: string, at: number): VideoSpan | null {
  if (current === null || current.videoId !== videoId || at < current.endMs || at - current.endMs > maxStepMs) {
    return null;
  }
  return { ...current, endMs: at };
}

function spansOf(spans: readonly VideoSpan[], videoId: string): WatchedSpan[] {
  return spans.filter((span) => span.videoId === videoId);
}

// 再生した範囲の判断（設計書の「動画を再生し再生した範囲を記録する」の3と4）。再生の枠から届いた位置を続けて見ている範囲にまとめ、
// 5秒ごとと、一時停止・移動・閉じるときに中核へ送る。送れなかった範囲は残し、次に送るときにまとめて送り直す（同じ範囲の再送は
// 中核がまとめるので結果は変わらない）。この画面で見た範囲は、保存を待たずに帯の再生した部分に足して見せる
export function useWatchedRange(projectId: string) {
  const { mutateAsync } = useUpdateWatchedRangeMutation();
  // 今続けて見ている範囲。一時停止・移動・閉じるときに閉じる
  const open = useRef<VideoSpan | null>(null);
  // まだ送れていない閉じた範囲
  const unsent = useRef<VideoSpan[]>([]);
  // 最後に送った時刻。初めの位置で、まだ長さの無い範囲を送ろうとしたときに今の時刻になる
  const lastSentAt = useRef(0);
  // この画面で見た範囲（閉じた範囲と今の範囲）。帯に見せる
  const [seen, setSeen] = useState<VideoSpan[]>([]);
  const closed = useRef<VideoSpan[]>([]);

  const show = useCallback(() => {
    const current = open.current;
    setSeen(current === null || current.endMs <= current.startMs ? [...closed.current] : [...closed.current, current]);
  }, []);

  const closeOpen = useCallback(() => {
    const current = open.current;
    open.current = null;
    if (current !== null && current.endMs > current.startMs) {
      unsent.current.push(current);
      closed.current.push(current);
    }
  }, []);

  // 1つの範囲を送る。失敗したら残して、次に送るときに送り直す
  const save = useCallback(
    async (span: VideoSpan) => {
      try {
        await mutateAsync({ projectId, videoId: span.videoId, startMs: span.startMs, endMs: span.endMs });
      } catch {
        unsent.current.push(span);
      }
    },
    [mutateAsync, projectId],
  );

  // まだ送れていない範囲と今の範囲を、動画ごとにまとめて送る
  const send = useCallback(() => {
    const current = open.current;
    const batch = current !== null && current.endMs > current.startMs ? [...unsent.current, current] : unsent.current;
    unsent.current = [];
    lastSentAt.current = Date.now();
    for (const videoId of new Set(batch.map((span) => span.videoId))) {
      for (const span of mergeSpans(spansOf(batch, videoId))) {
        void save({ videoId, ...span });
      }
    }
  }, [save]);

  // 再生の枠から位置が届いた。続きなら今の範囲を伸ばし、飛んだら（移動）前の範囲を閉じて送る。止まったら閉じて送る
  const observe = useCallback(
    (videoId: string, durationMs: number, ms: number, playing: boolean) => {
      const at = trustedMs(ms, durationMs);
      if (at === null) {
        return;
      }
      const before = open.current;
      const extended = continued(before, videoId, at);
      if (extended === null) {
        closeOpen();
      }
      open.current = extended ?? (playing ? { videoId, startMs: at, endMs: at } : null);
      if (!playing) {
        closeOpen();
      }
      const moved = before !== null && extended === null;
      if (!playing || moved || Date.now() - lastSentAt.current >= sendEveryMs) {
        send();
      }
      show();
    },
    [closeOpen, send, show],
  );

  // 再生の枠を閉じる・別の時刻へ移るときに、今の範囲を閉じて送る
  const leave = useCallback(() => {
    closeOpen();
    send();
    show();
  }, [closeOpen, send, show]);

  // 帯に見せる再生した範囲。保存した範囲に、この画面で見た範囲を足してまとめる
  const watchedOf = (video: VideoResponse): WatchedSpan[] =>
    mergeSpans([...(video.watched ?? []), ...spansOf(seen, video.id)]);

  return { observe, leave, watchedOf };
}

function totalMs(spans: readonly WatchedSpan[]): number {
  return spans.reduce((sum, span) => sum + span.endMs - span.startMs, 0);
}

// 再生した長さと動画の長さの文（「再生 2:00 / 10:00」）。再生した部分を帯の色だけでなく文でも示す（rules 10.4）
export function watchedText(video: VideoResponse, watched: readonly WatchedSpan[]): string {
  return `再生 ${formatPlayTime(totalMs(watched))} / ${formatPlayTime(video.durationMs)}`;
}
