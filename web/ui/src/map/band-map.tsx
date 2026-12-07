import type * as React from "react";
import type { BandMapFold } from "@learning-tree/ui/map/band-map-fold";
import { useId, useRef } from "react";
import type { MenuHandle } from "@learning-tree/ui/components/menu";
import { MenuHandleContext } from "@learning-tree/ui/components/menu";
import { cn } from "@learning-tree/ui/lib/utils";
import { BandMapFoldButton } from "@learning-tree/ui/map/band-map-fold";
import type { FoldPlace } from "@learning-tree/ui/lib/band-map-fold-place";
import { cutTimeBox, foldPlaces } from "@learning-tree/ui/lib/band-map-fold-place";

// 動画の中の範囲（ミリ秒）。終わりは始まりより後
export type BandMapSpan = { startMs: number; endMs: number };

// 帯の上の切り出し点。atMs はその帯の動画の中の時刻、time は時刻の文（リンクの青で出す）、label は読み上げる名前。
// fold は枝の開き閉じで、出さなければ null
export type { BandMapFold };

// 1つの帯の cuts は時刻の順に渡す（開き閉じのボタンが重なるときに、後のボタンを右へ寄せる順）
export type BandMapCut = { id: string; atMs: number; time: string; label: string; fold: BandMapFold | null };

// 帯のマップの1段（1本の動画）。上から並べる順に渡す。offsetMs はマップの左端から帯の始まりまで、lengthMs は帯の長さ。
// parentId は枝を引く親の段（元の動画は null）、depth は階層（0 が元の動画。深いほど帯を細くする）。
// making は作成中で、灰色の点線で描く。playing は再生の枠で開いている帯で、枠をブランドの青にする。
// headMs は再生位置の印を出す、帯の中の時刻（出さなければ null）。header は帯の上の行に出す題などで、使う側が組む。
// 行の幅は箱より 14rem（「…」の一覧と間）狭く、はみ出した所は切れるので、使う側は切ってよい文（題）に min-w-0 truncate を付け、
// 札など切ってはいけないものに shrink-0 を付ける。
// menu は帯の上の行の題の右に出す「…」の Menu で、出さなければ null。帯と切り出し点の Shift+F10 でも開く。
// Menu の align は start にする（一覧を「…」の左にそろえて右へ開く。行の箱はその向きで切れないように空ける）。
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
  menu: React.ReactElement | null;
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
// 帯の上の行の「…」（Menu の開くボタン。晴天の size-11）の高さ。行より高いので、行の中心に合わせて上下にはみ出す分を
// 箱に足し、いちばん上の段がマップの上で切れないよう、マップの上にも同じだけ空ける
const menuButtonHeight = 44;
// 階層ごとの帯の太さ（元の動画・派生・派生の派生・その下）。深いほど細くし、それより深い帯は下限の太さで止める
// （人が決めた（2026-12-07、PR #197））。下限の 8px は、再生した部分の青と作成中の点線（6 4・2px）の枠が見分けられる細さとして
// 選んだ。押せる所は描く太さと分け、帯も切り出し点も 24px 以上にする（WCAG 2.2 の 2.5.8 の押す的の最小 24×24 CSS px）
const rootThickness = 28;
const childThickness = 20;
const grandchildThickness = 14;
const deeperThickness = 10;
const thicknesses = [rootThickness, childThickness, grandchildThickness, deeperThickness] as const;
const minThickness = 8;
const minTarget = 24;
// 切り出し点のフォーカスの輪（focus-ring の 2px と、離す 2px）が foreignObject に切られないよう、箱を周りに広げる幅
const focusRingSpace = 4;
// 枝の帯の上の行は、枝の線から少し右に寄せる。元の動画は帯の左端にそろえる
const childHeaderGap = 8;
const rootHeaderShift = -4;
// 帯の上の行の幅の下限と、マップの右の余白
const headerMinWidth = 480;
// 帯の上の行の右に空ける「…」の一覧の幅（一覧の min-w-55 と間の gap-1 で 14rem。ブラウザの既定の 1rem の 16px で数える）。行の幅の下限はこれとは別に取る
const menuListSpace = 224;
const mapPadding = 24;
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
  return thicknesses[depth] ?? minThickness;
}

function px(ms: number): number {
  return ms * pxPerMs;
}

function half(value: number): number {
  return value / sides;
}

// 帯の上の行の「…」が行の上にはみ出す高さ。マップの上の余白にもする
const headerOverhang = half(menuButtonHeight - headerHeight);

// 段の上端
function laneTop(index: number): number {
  return headerOverhang + index * laneHeight;
}

// 帯の上下の位置（段の番号から）
function bandBox(index: number, lane: BandMapLane): Box {
  const thickness = thicknessOf(lane.depth);
  const mid = laneTop(index) + bandMid;
  return { x: px(lane.offsetMs), y: mid - half(thickness), width: px(lane.lengthMs), height: thickness, mid };
}

function strokeOf(lane: BandMapLane): number {
  if (lane.making) {
    return lineWidth;
  }
  return lane.playing ? playingStroke : bandStroke;
}

// 動画のメニューを開くキー（Shift+F10 と ContextMenu キー）
function isMenuKey(event: React.KeyboardEvent): boolean {
  return (event.key === "F10" && event.shiftKey) || event.key === "ContextMenu";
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

type CutButtonProps = { cut: BandMapCut; box: Box; place: FoldPlace | null; onPlay: () => void };

// 切り出し点のボタン。押せる所は切り出し点に重ねた輪（18px）とその周りの 24px だけにし、輪の右の帯は帯のボタンが受ける。
// 時刻の文は押せない文として、輪の右下（帯の下、枝の線の右）に出す。枝の開き閉じがあれば、そのボタンを place の位置（ふだんは
// 切り出し点の真下）に置き（Tab では切り出し点の次に移る）、時刻の文はその右に出す（置き方は cutTimeBox）
function CutButton({ cut, box, place, onPlay }: CutButtonProps) {
  const x = box.x + px(cut.atMs);
  const time = cutTimeBox(x, box.y + box.height, place);
  return (
    <>
      <foreignObject x={time.x} y={time.y} width={time.width} height={time.height} className="pointer-events-none">
        <span aria-hidden="true" className="text-caption font-bold text-link">
          {cut.time}
        </span>
      </foreignObject>
      {/* 箱は輪の分だけ広げ、広げた所は押せない（下の帯が受ける）。押せるのはボタンの 24px だけ */}
      <foreignObject
        x={x - half(minTarget) - focusRingSpace}
        y={box.mid - half(minTarget) - focusRingSpace}
        width={minTarget + focusRingSpace * sides}
        height={minTarget + focusRingSpace * sides}
        className="pointer-events-none"
      >
        <button
          type="button"
          aria-label={cut.label}
          className="pointer-events-auto m-1 flex size-6 cursor-pointer items-center justify-center rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          onClick={onPlay}
        >
          <span aria-hidden="true" className="size-4.5 rounded-full border-3 border-primary bg-card ring-2 ring-card" />
        </button>
      </foreignObject>
      {cut.fold === null || place === null ? null : <BandMapFoldButton fold={cut.fold} x={place.x} y={time.foldY} />}
    </>
  );
}

// 帯を押して再生するボタン。描く帯が細くても、押せる高さは 24px 以上にする（帯の中心に合わせる）
function BandButton({ lane, box, onPlay }: { lane: BandMapLane; box: Box; onPlay: (atMs: number) => void }) {
  const height = Math.max(box.height, minTarget);
  return (
    <foreignObject x={box.x} y={box.mid - half(height)} width={box.width} height={height}>
      <button
        type="button"
        aria-label={lane.playLabel ?? undefined}
        className="block size-full cursor-pointer rounded-[6px] outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
        onClick={(event) => {
          onPlay(playAt(event, lane.lengthMs));
        }}
      />
    </foreignObject>
  );
}

// 帯の上の行（題などと「…」の Menu）。Menu の一覧が下の帯に重なって見えるよう、段の中で最後に描き、箱を段の下まで広げる。
// 広げた箱は押せなくし（下の帯と切り出し点が受ける）、押せるのは行の中身と Menu だけにする。箱は行の左からマップの右端まで。
// 一覧は「…」の左にそろえて右へ開くので、題の幅を一覧の幅（min-w-55）と間（gap-1）の分（14rem）だけ箱より狭くし、一覧が箱の左右で
// 切れないようにする（題の幅は SVG の座標で決まらないので、class の calc で書く）
function LaneHeader({ lane, x, y, width }: { lane: BandMapLane; x: number; y: number; width: number }) {
  return (
    <foreignObject x={x} y={y} width={width} height={laneHeight + headerOverhang} className="pointer-events-none">
      <div className="flex h-11 items-center gap-1">
        <div className="pointer-events-auto flex max-w-[calc(100%-14rem)] min-w-0 items-center gap-2 overflow-hidden whitespace-nowrap">
          {lane.header}
        </div>
        {lane.menu === null ? null : <div className="pointer-events-auto shrink-0">{lane.menu}</div>}
      </div>
    </foreignObject>
  );
}

type LaneProps = {
  lane: BandMapLane;
  index: number;
  clipId: string;
  mapWidth: number;
  onPlay: (laneId: string, atMs: number) => void;
};

// 帯のマップの1段。帯と切り出し点で Shift+F10（か ContextMenu キー）を押すと、その段の「…」の Menu を開き、閉じたら押した所へ戻る。
// キーは段で受け、「…」の Menu の中（開くボタンと一覧）で押したものは Menu に任せる
function Lane({ lane, index, clipId, mapWidth, onPlay }: LaneProps) {
  const menuRef = useRef<MenuHandle>(null);
  const box = bandBox(index, lane);
  const folds = foldPlaces(
    lane.cuts.filter((cut) => cut.fold !== null).map((cut) => ({ id: cut.id, x: box.x + px(cut.atMs) })),
  );
  const headerX = Math.max(box.x + (lane.parentId === null ? rootHeaderShift : childHeaderGap), 0);
  const openMenu = (event: React.KeyboardEvent<SVGGElement>) => {
    const from = event.target;
    if (isMenuKey(event) && from instanceof HTMLButtonElement && from.closest('[data-slot="menu"]') === null) {
      event.preventDefault();
      menuRef.current?.open(from);
    }
  };
  return (
    <g onKeyDown={openMenu}>
      <BandShape lane={lane} box={box} clipId={clipId} />
      {lane.playLabel === null ? null : (
        <BandButton
          lane={lane}
          box={box}
          onPlay={(atMs) => {
            onPlay(lane.id, atMs);
          }}
        />
      )}
      {lane.cuts.map((cut) => (
        <CutButton
          key={cut.id}
          cut={cut}
          box={box}
          place={folds.get(cut.id) ?? null}
          onPlay={() => {
            onPlay(lane.id, cut.atMs);
          }}
        />
      ))}
      {lane.headMs === null ? null : <PlayHead box={box} headMs={lane.headMs} />}
      <MenuHandleContext value={menuRef}>
        <LaneHeader lane={lane} x={headerX} y={laneTop(index) - headerOverhang} width={mapWidth - headerX} />
      </MenuHandleContext>
    </g>
  );
}

// 帯のマップ（ui.md の「ツリー（帯のマップと再生の枠）」）。1本の動画を始まりから終わりまでの帯で表し、切り出し点から派生の帯へ枝を出す。
// 位置はミリ秒を px にした SVG の座標で描き、style を書かない。押せるもの（帯と切り出し点と「…」）は foreignObject の中のボタンにし、
// Tab で上の段から順に（段の中は帯・切り出し点とその枝の開き閉じ・「…」の順に）移れて Enter で再生でき、Shift+F10 で動画のメニューを開ける。色は役割で塗る：まだ再生していない帯は tint、再生した部分と再生中の帯の枠は brand、
// 再生位置の印は brand-edge、切り出し点の時刻は link、作成中の帯は muted の点線
export function BandMap({ lanes, onPlay, className }: BandMapProps) {
  const uid = useId();
  const rowOf = new Map(lanes.map((lane, index) => [lane.id, { lane, index }]));
  const width =
    Math.max(
      0,
      ...lanes.map((lane) => px(lane.offsetMs + lane.lengthMs) + mapPadding),
      ...lanes.map((lane) => px(lane.offsetMs) + headerMinWidth + menuListSpace),
    ) || headerMinWidth;
  const height = headerOverhang + lanes.length * laneHeight;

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
        {lanes.map((lane, index) => (
          <Lane
            key={lane.id}
            lane={lane}
            index={index}
            clipId={`${uid}-clip-${lane.id}`}
            mapWidth={width}
            onPlay={onPlay}
          />
        ))}
      </svg>
    </div>
  );
}
