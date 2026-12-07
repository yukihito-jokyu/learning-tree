// 最初の描画の前に端末の明暗を当てる。明暗の決め方の正本と、端末の明暗が変わったときの当て直しは、
// web/ui の watchSystemTheme（src/main.tsx から呼ぶ）にある。CSP の script-src 'self' に通すため、index.html に直接書かずにこのファイルに置く
document.documentElement.dataset.theme = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
