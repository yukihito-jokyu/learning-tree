import {
  cutImageAt,
  cutImageSize,
  imageTop,
  startImageSize,
  startImageX,
} from "@learning-tree/ui/lib/band-map-image-place";
import { cn } from "@learning-tree/ui/lib/utils";

// 帯に重ねる画面の画像（F011 の「帯の上には、動画の始まりの画面と切り出し点の画面を重ねて表示する」）。src は画像の住所
// （data: の JPEG など）で、まだ画像が無ければ null。text は画像が無いときに画像の場所に出す文（始まりは動画の題、切り出し点は用語）
export type BandMapImage = { src: string | null; text: string };

type BandMapImageBoxProps = {
  image: BandMapImage;
  x: number;
  y: number;
  size: { width: number; height: number };
  // 画像の縁の形。帯の役割と同じ色にする：ふつうは hairline、再生中は brand、作成中は muted の点線、切り出し点は link
  edge: "plain" | "playing" | "making" | "cut";
};

const edgeClass = {
  plain: "border border-border",
  playing: "border-3 border-primary",
  making: "border-2 border-dashed border-muted-foreground",
  cut: "border-2 border-link",
} as const;

// 画面の画像を1枚、帯の上に重ねて描く。押せない絵にし（pointer-events-none）、押すと下の帯と切り出し点が受ける。
// 読み上げは帯と切り出し点のボタンの名前で足りるので、画像は読み上げない（aria-hidden）。
// 画像が無ければ、同じ場所に text を出す（F011 の「画像がまだ無い帯は、画像の場所に動画の題を文字で出す」）
function BandMapImageBox({ image, x, y, size, edge }: BandMapImageBoxProps) {
  return (
    <foreignObject x={x} y={y} width={size.width} height={size.height} className="pointer-events-none">
      <div
        aria-hidden="true"
        data-slot="band-map-image"
        className={cn("size-full overflow-hidden rounded-sm bg-card shadow-card", edgeClass[edge])}
      >
        {image.src === null ? (
          <p className="line-clamp-3 p-2 text-caption font-bold break-all text-foreground">{image.text}</p>
        ) : (
          <img src={image.src} alt="" draggable={false} className="block size-full object-cover" />
        )}
      </div>
    </foreignObject>
  );
}

type BandMapLaneImagesProps = {
  image: BandMapImage;
  depth: number;
  making: boolean;
  playing: boolean;
  // 段の上端、帯の左端と中心、切り出し点の x と画像
  top: number;
  bandX: number;
  mid: number;
  cuts: Array<{ id: string; x: number; image: BandMapImage }>;
};

// 1段の画面の画像。帯の始まりに始まりの画像を、各切り出し点に切り出し点の画像を重ねる。縁は帯の役割に合わせる
export function BandMapLaneImages({ image, depth, making, playing, top, bandX, mid, cuts }: BandMapLaneImagesProps) {
  let edge: "plain" | "playing" | "making" = "plain";
  if (making) {
    edge = "making";
  } else if (playing) {
    edge = "playing";
  }
  return (
    <>
      <BandMapImageBox
        image={image}
        x={startImageX(bandX, depth)}
        y={top + imageTop}
        size={startImageSize}
        edge={edge}
      />
      {cuts.map((cut) => {
        const at = cutImageAt(cut.x, mid);
        return <BandMapImageBox key={cut.id} image={cut.image} x={at.x} y={at.y} size={cutImageSize} edge="cut" />;
      })}
    </>
  );
}
