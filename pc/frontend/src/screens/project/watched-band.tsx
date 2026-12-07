import type { WatchedSpan } from "./use-watched-range";

type WatchedBandProps = {
  durationMs: number;
  watched: WatchedSpan[];
};

// 動画の帯と、その再生した部分（基本設計の「薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分」）。
// 位置は動画の長さを幅にした SVG の座標で描き、style を書かない。帯のマップ（#51）ができたら、帯の上の塗りに移す。
// 再生した長さは呼び手が文字でも示すので、ここは読み上げない
export function WatchedBand({ durationMs, watched }: WatchedBandProps) {
  return (
    <svg
      aria-hidden="true"
      viewBox={`0 0 ${Math.max(durationMs, 1)} 1`}
      preserveAspectRatio="none"
      className="h-2 w-full overflow-hidden rounded-full bg-muted"
    >
      {watched.map((span) => (
        <rect
          key={span.startMs}
          x={span.startMs}
          width={span.endMs - span.startMs}
          y={0}
          height={1}
          className="fill-primary"
        />
      ))}
    </svg>
  );
}
