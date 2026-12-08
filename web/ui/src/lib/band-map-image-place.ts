// 帯に重ねる画面の画像の大きさと置き場所（デザインの BandMapD の「画面も表示」の段。人が決めた（2026-12-08、PR #221 の質問で答えた））。
// 始まりは 192×108、切り出し点は 128×72 で、始まりを大きく出す（F011 の2）
export const startImageSize = { width: 192, height: 108 } as const;
export const cutImageSize = { width: 128, height: 72 } as const;
// 段の上端から始まりの画像の上端まで（帯の上の行の下）
export const imageTop = 32;
// 派生の始まりの画像は、枝の線が画像の上の縁に下りるよう、帯の始まりから左へ寄せる（デザインの BandMapD の 24px）
const childImageShift = 24;
// 真ん中を求めるときに割る数
const sides = 2;

// 始まりの画像の左端。元の動画は帯の左端にそろえ、派生は左へ寄せる。マップの左で切れないよう 0 で止める
export function startImageX(bandX: number, depth: number): number {
  return Math.max(depth === 0 ? bandX : bandX - childImageShift, 0);
}

// 切り出し点の画像の左上（切り出し点 cutX と帯の中心 mid に真ん中をそろえる。マップの左で切れないよう 0 で止める）
export function cutImageAt(cutX: number, mid: number): { x: number; y: number } {
  return { x: Math.max(cutX - cutImageSize.width / sides, 0), y: mid - cutImageSize.height / sides };
}

// 切り出し点の画像の下端。切り出し点の時刻の文と開き閉じのボタンはこの下に置き、枝の線もここから出す
export function cutsBottom(mid: number): number {
  return mid + cutImageSize.height / sides;
}
