import type * as React from "react";
import type { BandMapFold } from "@learning-tree/ui/map/band-map-fold";
import { useId, useRef } from "react";
import type { MenuHandle } from "@learning-tree/ui/components/menu";
import { MenuHandleContext } from "@learning-tree/ui/components/menu";
import { cn } from "@learning-tree/ui/lib/utils";
import type { FoldPlace } from "@learning-tree/ui/lib/band-map-fold-place";
import { branchPath, foldPlaces } from "@learning-tree/ui/lib/band-map-fold-place";
import { BandMapBandButton } from "@learning-tree/ui/map/band-map-band-button";
import { BandMapCutButton } from "@learning-tree/ui/map/band-map-cut";
import type { BandMapImage } from "@learning-tree/ui/map/band-map-image";
import { BandMapLaneImages } from "@learning-tree/ui/map/band-map-image";
import { cutImageSize, cutsBottom, imageTop, startImageSize } from "@learning-tree/ui/lib/band-map-image-place";
import type { BandPlace } from "@learning-tree/ui/lib/band-map-scale";
import { placeBands, xOfTime } from "@learning-tree/ui/lib/band-map-scale";

// 動画の中の範囲（ミリ秒）。終わりは始まりより後
export type BandMapSpan = { startMs: number; endMs: number };

// 帯の上の切り出し点。atMs はその帯の動画の中の時刻、time は時刻の文（リンクの青で出す）、label は読み上げる名前。
// fold は枝の開き閉じで、出さなければ null。selected は選んでいる切り出し点（何を選んでいるとするかは使う側が決める）
export type { BandMapFold, BandMapImage };

// image は切り出し点に重ねる、切り出し点の画面の画像（無ければ用語を文字で出す）
// 1つの帯の cuts は時刻の順に渡す（開き閉じのボタンが重なるときに、後のボタンを右へ寄せる順）
export type BandMapCut = {
  id: string;
  atMs: number;
  time: string;
  label: string;
  fold: BandMapFold | null;
  image: BandMapImage;
  selected: boolean;
};

// 帯のマップの1段（1本の動画）。上から並べる順に（親を子より先に）渡す。lengthMs は動画の長さで、帯の見た目の長さは
// band-map-scale が決める。parentId は枝を引く親の段（元の動画は null）で、派生の帯は親の帯の上の、id が同じ切り出し点から始める。
// depth は階層（0 が元の動画。深いほど帯を細くする）。
// making は作成中で、灰色の点線で描く。playing は再生の枠で開いている帯で、枠をブランドの青にする。
// headMs は再生位置の印を出す、帯の中の時刻（出さなければ null）。header は帯の上の行に出す題などで、使う側が組む。
// 行の幅は箱より 14rem（「…」の一覧と間）狭く、はみ出した所は切れるので、使う側は切ってよい文（題）に min-w-0 truncate を付け、
// 札など切ってはいけないものに shrink-0 を付ける。
// menu は帯の上の行の題の右に出す「…」の Menu で、出さなければ null。帯と切り出し点の Shift+F10 でも開く。
// Menu の align は start にする（一覧を「…」の左にそろえて右へ開く。行の箱はその向きで切れないように空ける）。
// playLabel は帯を押して再生するボタンの読み上げる名前で、再生できない帯は null。
// image は帯の始まりに重ねる、始まりの画面の画像（無ければ動画の題を文字で出す）
export type BandMapLane = {
  id: string;
  parentId: string | null;
  depth: number;
  lengthMs: number;
  making: boolean;
  playing: boolean;
  watched: BandMapSpan[];
  headMs: number | null;
  cuts: BandMapCut[];
  header: React.ReactNode;
  menu: React.ReactElement | null;
  playLabel: string | null;
  image: BandMapImage;
};

type BandMapProps = {
  lanes: BandMapLane[];
  // 帯か切り出し点が選ばれた。laneId の動画を atMs から再生する
  onPlay: (laneId: string, atMs: number) => void;
  className?: string;
};

// 1段の高さ、帯の中心の高さ、帯の上の行の高さ、始まりの画像の上端（デザインの「画面も表示」の段。人が決めた（2026-12-08、PR #221 の質問で答えた））
const laneHeight = 156;
const bandMid = 86;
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

function half(value: number): number {
  return value / sides;
}

// 帯の上の行の「…」が行の上にはみ出す高さ。マップの上の余白にもする
const headerOverhang = half(menuButtonHeight - headerHeight);

// 段の上端
function laneTop(index: number): number {
  return headerOverhang + index * laneHeight;
}

// 帯の中の時刻の x（帯の上に秒の割合で当てはめる）
function timeX(box: Box, lane: BandMapLane, atMs: number): number {
  return box.x + xOfTime(atMs, lane.lengthMs, box.width);
}

// 1段の帯の箱（左右は placeBands の置き場所、上下は段の番号から）と、切り出し点の x（lane.cuts の順）
type LanePlace = { box: Box; cuts: Array<{ cut: BandMapCut; x: number }> };

function lanePlace(index: number, lane: BandMapLane, place: BandPlace): LanePlace {
  const thickness = thicknessOf(lane.depth);
  const mid = laneTop(index) + bandMid;
  const box = { x: place.x, y: mid - half(thickness), width: place.width, height: thickness, mid };
  return { box, cuts: lane.cuts.map((cut) => ({ cut, x: timeX(box, lane, cut.atMs) })) };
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

// 帯を押せる箱。描く帯が細くても、押せる高さは 24px 以上にする（帯の中心に合わせる）
function pressBox(box: Box): Box {
  const height = Math.max(box.height, minTarget);
  return { ...box, y: box.mid - half(height), height };
}

// 帯の地と枠と、再生した部分（押せない絵の部分）
function BandShape({ lane, box, clipId }: { lane: BandMapLane; box: Box; clipId: string }) {
  const at = (ms: number) => timeX(box, lane, ms);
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
            x={at(span.startMs)}
            y={box.y}
            width={at(span.endMs) - at(span.startMs)}
            height={box.height}
            className="fill-primary"
          />
        ))}
      </g>
    </>
  );
}

// 再生位置の印。切り出し点のボタンより上に描き、押すのは下のボタンに通す
function PlayHead({ box, x }: { box: Box; x: number }) {
  return (
    <rect
      x={x - half(headWidth)}
      y={box.y - headOverhang}
      width={headWidth}
      height={box.height + headOverhang * sides}
      rx={half(headWidth)}
      strokeWidth={lineWidth}
      className="pointer-events-none fill-brand-edge stroke-card"
    />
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
  place: LanePlace;
  clipId: string;
  mapWidth: number;
  // この段の切り出し点の開き閉じのボタンの置き場所（切り出し点の id から）と、親の段から来る枝の線の x（元の動画は null）
  folds: Map<string, FoldPlace>;
  branchX: number | null;
  onPlay: (laneId: string, atMs: number) => void;
};

// 帯のマップの1段。帯と切り出し点で Shift+F10（か ContextMenu キー）を押すと、その段の「…」の Menu を開き、閉じたら押した所へ戻る。
// キーは段で受け、「…」の Menu の中（開くボタンと一覧）で押したものは Menu に任せる
function Lane({ lane, index, place, clipId, mapWidth, folds, branchX, onPlay }: LaneProps) {
  const menuRef = useRef<MenuHandle>(null);
  const { box, cuts } = place;
  // 派生の帯の上の行は枝の線の右に寄せる（寄せた印から引いた線が題に重ならないよう、線が帯の中に下りるときは線から測る）
  const headerX = Math.max(branchX === null ? box.x + rootHeaderShift : Math.max(box.x, branchX) + childHeaderGap, 0);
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
      <BandMapLaneImages
        image={lane.image}
        depth={lane.depth}
        making={lane.making}
        playing={lane.playing}
        top={laneTop(index)}
        bandX={box.x}
        mid={box.mid}
        cuts={cuts.map(({ cut, x }) => ({ ...cut, x }))}
        onPlayStart={
          lane.playLabel === null
            ? null
            : () => {
                onPlay(lane.id, 0);
              }
        }
      />
      {/* 帯のボタンは画像の上に描き、画像に重なる所でもフォーカスの輪が見え、押せるようにする */}
      {lane.playLabel === null ? null : (
        <BandMapBandButton
          label={lane.playLabel}
          box={pressBox(box)}
          lengthMs={lane.lengthMs}
          onPlay={(atMs) => {
            onPlay(lane.id, atMs);
          }}
        />
      )}
      {cuts.map(({ cut, x }) => (
        <BandMapCutButton
          key={cut.id}
          cut={cut}
          x={x}
          mid={box.mid}
          bottom={cutsBottom(box.mid)}
          place={folds.get(cut.id) ?? null}
          onPlay={() => {
            onPlay(lane.id, cut.atMs);
          }}
        />
      ))}
      {lane.headMs === null ? null : <PlayHead box={box} x={timeX(box, lane, lane.headMs)} />}
      <MenuHandleContext value={menuRef}>
        <LaneHeader lane={lane} x={headerX} y={laneTop(index) - headerOverhang} width={mapWidth - headerX} />
      </MenuHandleContext>
    </g>
  );
}

// 帯のマップ（ui.md の「ツリー（帯のマップと再生の枠）」）。1本の動画を始まりから終わりまでの帯で表し、切り出し点から派生の帯へ枝を出す。
// 帯の長さは band-map-scale が決め、時刻はその帯の上に秒の割合で当てはめた SVG の座標で描き、style を書かない。押せるもの（帯と切り出し点と「…」）は foreignObject の中のボタンにし、
// Tab で上の段から順に（段の中は帯・切り出し点とその枝の開き閉じ・「…」の順に）移れて Enter で再生でき、Shift+F10 で動画のメニューを開ける。色は役割で塗る：まだ再生していない帯は tint、再生した部分と再生中の帯の枠は brand、
// 再生位置の印と選んでいる切り出し点の縁は brand-edge、切り出し点の時刻と選んでいる用語の印は link、作成中の帯は muted の点線
export function BandMap({ lanes, onPlay, className }: BandMapProps) {
  const uid = useId();
  const rows = placeBands(lanes).map(({ lane, band }, index) => ({ lane, index, place: lanePlace(index, lane, band) }));
  const rowOf = new Map(rows.map((row) => [row.lane.id, row]));
  const width =
    Math.max(
      0,
      ...rows.map(({ place: { box } }) => box.x + box.width + mapPadding),
      ...rows.map(({ place: { box } }) => box.x + headerMinWidth + menuListSpace),
      ...rows.map(({ place: { box } }) => box.x + startImageSize.width + mapPadding),
      ...rows.flatMap(({ place }) => place.cuts.map(({ x }) => x + half(cutImageSize.width) + mapPadding)),
    ) || headerMinWidth;
  const height = headerOverhang + lanes.length * laneHeight;
  // 段ごとの開き閉じのボタンの置き場所（段の id から）。寄せたボタンが SVG の右端で切れないよう、SVG の幅の中に詰める
  const foldsOf = new Map(
    rows.map(({ lane, place }) => [
      lane.id,
      foldPlaces(
        place.cuts.filter(({ cut }) => cut.fold !== null).map(({ cut, x }) => ({ id: cut.id, x })),
        width,
      ),
    ]),
  );

  return (
    <div data-slot="band-map" className={cn("overflow-x-auto px-3 py-5", className)}>
      <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} className="mx-auto block">
        {rows.map(({ lane, index, place }) => {
          const fold = lane.parentId === null ? undefined : foldsOf.get(lane.parentId)?.get(lane.id);
          return (
            <Lane
              key={lane.id}
              lane={lane}
              index={index}
              place={place}
              clipId={`${uid}-clip-${lane.id}`}
              mapWidth={width}
              folds={foldsOf.get(lane.id) ?? new Map<string, FoldPlace>()}
              branchX={lane.parentId === null ? null : (fold?.x ?? place.box.x)}
              onPlay={onPlay}
            />
          );
        })}
        {/* 枝の線は段の後に描く。寄せた印から下ろす線が、間の段の帯の下に隠れて、その帯から出ているように見えないようにするため */}
        {rows.map(({ lane, index, place }) => {
          const parent = lane.parentId === null ? undefined : rowOf.get(lane.parentId);
          if (parent === undefined) {
            return null;
          }
          const fold = foldsOf.get(parent.lane.id)?.get(lane.id) ?? null;
          return (
            <path
              key={`line-${lane.id}`}
              d={branchPath(cutsBottom(parent.place.box.mid), { ...place.box, y: laneTop(index) + imageTop }, fold)}
              fill="none"
              strokeWidth={lineWidth}
              className="pointer-events-none stroke-muted-foreground"
            />
          );
        })}
      </svg>
    </div>
  );
}
