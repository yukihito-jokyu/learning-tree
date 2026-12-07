// 最上層（top layer）に出す部品（Menu の一覧・Tooltip の吹き出し）が使う手立て。
// 最上層に出すと、置く面（帯のマップの foreignObject やカード）の大きさや overflow で切れず、後に描くほかの段にも隠れない。
// 置き場所は出したときの開くボタン（包む枠）の位置から決めるので、画面か置く面が動いたら閉じる

// element を popover（manual）にして最上層に出す。jsdom（テスト）は popover を開けないので、開けるときだけ出す
export function showInTopLayer(element: HTMLElement) {
  if ("showPopover" in element) {
    element.setAttribute("popover", "manual");
    element.showPopover();
  }
}

// 送り（scroll。どの面の送りでも受ける）と窓の大きさの変化で onMove を呼ぶ。返す関数は見張りを外す
export function watchViewportMove(onMove: () => void): () => void {
  window.addEventListener("scroll", onMove, true);
  window.addEventListener("resize", onMove);
  return () => {
    window.removeEventListener("scroll", onMove, true);
    window.removeEventListener("resize", onMove);
  };
}
