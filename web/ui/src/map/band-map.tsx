import type * as React from "react";
import { useId } from "react";
import { cn } from "@learning-tree/ui/lib/utils";

// 動画の中の範囲（ミリ秒）。終わりは始まりより後
export type BandMapSpan = { startMs: number; endMs: number };

// 帯の上の切り出し点。atMs はその帯の動画の中の時刻、time は時刻の文（リンクの青で出す）、label は読み上げる名前
export type BandMapCut = { id: string; atMs: number; time: string; label: string };

// 帯のマップの1段（1本の動画）。上から並べる順に渡す。offsetMs はマップの左端から帯の始まりまで、lengthMs は帯の長さ。
// parentId は枝を引く親の段（元の動画は null）、depth は階層（0 が元の動画。深いほど帯を細くする）。
// making は作成中で、灰色の点線で描く。playing は再生の枠で開いている帯で、枠をブランドの青にする。
// headMs は再生位置の印を出す、帯の中の時刻（出さなければ null）。header は帯の上の行に出す題などで、使う側が組む。
// playLabel は帯を押して再生するボタンの読み上げる名前で、再生できない帯は null
export type BandMapLane = {
  id: string;
  parentId: string | null;
  depth: number;
  offsetMs: number;
  lengthMs: number;
  making: boolean;
  playing: boolean;
  watched: BandMapSpan[];
  headMs: number | null;
  cuts: BandMapCut[];
  header: React.ReactNode;
  playLabel: string | null;
};

type BandMapProps = {
  lanes: BandMapLane[];
  // 帯か切り出し点が選ばれた。laneId の動画を atMs から再生する
  onPlay: (laneId: string, atMs: number) => void;
  className?: string;
};

// 1秒を 2px で描く（デザインの BandMapD の尺）。マップは横に長くなるので、枠の中で横に送る
const pxPerMs = 0.002;
// 1段の高さ、帯の中心の高さ、帯の上の行の高さ（デザインの「線だけ」の段）
const laneHeight = 100;
const bandMid = 44;
const headerHeight = 26;
// 階層ごとの帯の太さ（元の動画・派生・それより深い派生）
const rootThickness = 28;
const childThickness = 20;
const deepThickness = 14;
// 枝の帯の上の行は、枝の線から少し右に寄せる。元の動画は帯の左端にそろえる
const childHeaderGap = 8;
const rootHeaderShift = -4;
// 帯の上の行の幅の下限と、マップの右の余白
const headerMinWidth = 480;
const mapPadding = 24;
// 切り出し点のボタンの大きさ。輪（18px）の中心を切り出し点に合わせる
const cutButton = { width: 96, height: 52, ringCenter: 12 } as const;
// 再生位置の印の幅と、帯からはみ出す長さ
const headWidth = 4;
const headOverhang = 8;
const bandRadius = 6;
// 線の太さ（枝の線と作成中の点線・ふつうの帯の枠・再生中の帯の枠）
const lineWidth = 2;
const bandStroke = 1;
const playingStroke = 3;
// 作成中の帯の点線
const makingDash = "6 4";
// 真ん中を求めるときに割る数
const sides = 2;

type Box = { x: number; y: number; width: number; height: number; mid: number };

function thicknessOf(depth: number): number {
  if (depth === 0) {
    return rootThickness;
  }
  return depth === 1 ? childThickness : deepThickness;
}

function px(ms: number): number {
  return ms * pxPerMs;
}

function half(value: number): number {
  return value / sides;
}

// 帯の上下の位置（段の番号から）
function bandBox(index: number, lane: BandMapLane): Box {
  const thickness = thicknessOf(lane.depth);
  const mid = index * laneHeight + bandMid;
  return { x: px(lane.offsetMs), y: mid - half(thickness), width: px(lane.lengthMs), height: thickness, mid };
}

function strokeOf(lane: BandMapLane): number {
  if (lane.making) {
    return lineWidth;
  }
  return lane.playing ? playingStroke : bandStroke;
}

// 押した位置を帯の中の時刻にする。キーボードで押したとき（detail が 0）は始まりから
function playAt(event: React.MouseEvent<HTMLButtonElement>, lengthMs: number): number {
  if (event.detail === 0) {
    return 0;
  }
  const rect = event.currentTarget.getBoundingClientRect();
  const ratio = rect.width > 0 ? (event.clientX - rect.left) / rect.width : 0;
  return Math.round(Math.min(Math.max(ratio, 0), 1) * lengthMs);
}

// 帯の地と枠と、再生した部分（押せない絵の部分）
function BandShape({ lane, box, clipId }: { lane: BandMapLane; box: Box; clipId: string }) {
  return (
    <>
      <clipPath id={clipId}>
        <rect x={box.x} y={box.y} width={box.width} height={box.height} rx={bandRadius} />
      </clipPath>
      <rect
        x={box.x}
        y={box.y}
        width={box.width}
        height={box.height}
        rx={bandRadius}
        strokeWidth={strokeOf(lane)}
        strokeDasharray={lane.making ? makingDash : undefined}
        className={cn(
          lane.making ? "fill-card stroke-muted-foreground" : "fill-muted stroke-border",
          lane.playing && "stroke-primary",
        )}
      />
      <g clipPath={`url(#${clipId})`}>
        {lane.watched.map((span) => (
          <rect
            key={span.startMs}
            x={box.x + px(span.startMs)}
            y={box.y}
            width={px(span.endMs - span.startMs)}
            height={box.height}
            className="fill-primary"
          />
        ))}
      </g>
    </>
  );
}

// 再生位置の印。切り出し点のボタンより上に描き、押すのは下のボタンに通す
function PlayHead({ box, headMs }: { box: Box; headMs: number }) {
  return (
    <rect
      x={box.x + px(headMs) - half(headWidth)}
      y={box.y - headOverhang}
      width={headWidth}
      height={box.height + headOverhang * sides}
      rx={half(headWidth)}
      strokeWidth={lineWidth}
      className="pointer-events-none fill-brand-edge stroke-card"
    />
  );
}

// 切り出し点のボタン。輪を切り出し点に重ね、時刻を枝の線の右に出す
function CutButton({ cut, box, onPlay }: { cut: BandMapCut; box: Box; onPlay: () => void }) {
  return (
    <foreignObject
      x={box.x + px(cut.atMs) - cutButton.ringCenter}
      y={box.mid - cutButton.ringCenter}
      width={cutButton.width}
      height={cutButton.height}
    >
      <button
        type="button"
        aria-label={cut.label}
        className="flex cursor-pointer flex-col items-start gap-2 rounded-sm p-0.75 outline-none focus-visible:ring-2 focus-visible:ring-ring"
        onClick={onPlay}
      >
        <span aria-hidden="true" className="size-4.5 rounded-full border-3 border-primary bg-card ring-2 ring-card" />
        <span aria-hidden="true" className="pl-5 text-caption font-bold text-link">
          {cut.time}
        </span>
      </button>
    </foreignObject>
  );
}

// 帯のマップ（ui.md の「ツリー（帯のマップと再生の枠）」）。1本の動画を始まりから終わりまでの帯で表し、切り出し点から派生の帯へ枝を出す。
// 位置はミリ秒を px にした SVG の座標で描き、style を書かない。押せるもの（帯と切り出し点）は foreignObject の中のボタンにし、
// Tab で上の段から順に移れて Enter で再生できる。色は役割で塗る：まだ再生していない帯は tint、再生した部分と再生中の帯の枠は brand、
// 再生位置の印は brand-edge、切り出し点の時刻は link、作成中の帯は muted の点線
export function BandMap({ lanes, onPlay, className }: BandMapProps) {
  const uid = useId();
  const rowOf = new Map(lanes.map((lane, index) => [lane.id, { lane, index }]));
  const width =
    Math.max(
      0,
      ...lanes.map((lane) => px(lane.offsetMs + lane.lengthMs) + mapPadding),
      ...lanes.map((lane) => px(lane.offsetMs) + headerMinWidth),
    ) || headerMinWidth;
  const height = lanes.length * laneHeight;

  return (
    <div data-slot="band-map" className={cn("overflow-x-auto px-3 py-5", className)}>
      <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} className="mx-auto block">
        {lanes.map((lane, index) => {
          const parentRow = lane.parentId === null ? undefined : rowOf.get(lane.parentId);
          if (parentRow === undefined) {
            return null;
          }
          const parent = bandBox(parentRow.index, parentRow.lane);
          const self = bandBox(index, lane);
          return (
            <line
              key={`line-${lane.id}`}
              x1={self.x}
              x2={self.x}
              y1={parent.y + parent.height}
              y2={self.y}
              strokeWidth={lineWidth}
              className="stroke-muted-foreground"
            />
          );
        })}
        {lanes.map((lane, index) => {
          const box = bandBox(index, lane);
          const headerX = Math.max(box.x + (lane.parentId === null ? rootHeaderShift : childHeaderGap), 0);
          return (
            <g key={lane.id}>
              <foreignObject x={headerX} y={index * laneHeight} width={width - headerX} height={headerHeight}>
                <div className="flex h-6.5 items-center gap-2 overflow-hidden whitespace-nowrap">{lane.header}</div>
              </foreignObject>
              <BandShape lane={lane} box={box} clipId={`${uid}-clip-${lane.id}`} />
              {lane.playLabel === null ? null : (
                <foreignObject x={box.x} y={box.y} width={box.width} height={box.height}>
                  <button
                    type="button"
                    aria-label={lane.playLabel}
                    className="block size-full cursor-pointer rounded-[6px] outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
                    onClick={(event) => {
                      onPlay(lane.id, playAt(event, lane.lengthMs));
                    }}
                  />
                </foreignObject>
              )}
              {lane.cuts.map((cut) => (
                <CutButton
                  key={cut.id}
                  cut={cut}
                  box={box}
                  onPlay={() => {
                    onPlay(lane.id, cut.atMs);
                  }}
                />
              ))}
              {lane.headMs === null ? null : <PlayHead box={box} headMs={lane.headMs} />}
            </g>
          );
        })}
      </svg>
    </div>
  );
}
