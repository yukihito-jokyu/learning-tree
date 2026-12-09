// ログは1通の type・id・code だけを残す。鍵・トークン・本文は残さない（設計書「取り次ぎ役との常時の接続（PC）」のエラーと終了値）
type LogEntry = { type: string; id?: string; code?: string };

export function logEvent(entry: LogEntry): void {
  // oxlint-disable-next-line eslint/no-console -- Workers のログは console でしか出せない。ここだけで出す
  console.log(JSON.stringify(entry));
}
