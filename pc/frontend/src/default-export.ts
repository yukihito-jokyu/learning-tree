// 既定の書き出しの設定の名前（app_settings の key）。設定の画面と、動画の書き出しの枠の初めの選択で使う
export const defaultExportKey = "default_export";

// 既定の書き出しの値（data.md の app_settings.default_export の「mp4かmp4,pptx」）
export type DefaultExport = "mp4" | "mp4,pptx";

// 選択肢の名前は ui.md の設定の「既定の書き出し（MP4だけ・MP4とPowerPoint）」
export const defaultExportOptions: ReadonlyArray<{ value: DefaultExport; label: string }> = [
  { value: "mp4", label: "MP4だけ" },
  { value: "mp4,pptx", label: "MP4とPowerPoint" },
];

// 保存した値から既定の書き出しを決める。保存していないか読めない値なら MP4 だけにする（ui.md の動画のメニューの書き出す）
export function toDefaultExport(value: string | undefined): DefaultExport {
  return value === "mp4,pptx" ? value : "mp4";
}

// 既定の書き出しを、書き出しの枠で選んでおく形式の並びにする
export function defaultExportFormats(value: DefaultExport): readonly string[] {
  return value.split(",");
}
