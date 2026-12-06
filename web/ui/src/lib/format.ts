// 画面に出す日付と時刻（rules 2.5）。引数は UTC のミリ秒の整数で、端末の時間帯で出す
const dateFormat = new Intl.DateTimeFormat("ja-JP", { month: "long", day: "numeric", weekday: "short" });
const dateWithYearFormat = new Intl.DateTimeFormat("ja-JP", {
  year: "numeric",
  month: "long",
  day: "numeric",
  weekday: "short",
});
const timeFormat = new Intl.DateTimeFormat("ja-JP", { hour: "numeric", minute: "2-digit", hourCycle: "h23" });

export function formatDate(ms: number): string {
  return dateFormat.format(ms);
}

export function formatDateWithYear(ms: number): string {
  return dateWithYearFormat.format(ms);
}

export function formatTime(ms: number): string {
  return timeFormat.format(ms);
}
