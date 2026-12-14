import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { Select } from "@learning-tree/ui/components/select";
import { TextField } from "@learning-tree/ui/components/text-field";
import type { VideoReparentOptions } from "./use-video-reparent";
import { useVideoReparent } from "./use-video-reparent";

// 切り出し元を付け替えるモーダル（デザインの BandMapD.dc.html の「付け替え」）。今の切り出し元、付け替え先の動画、時刻、
// 右寄せの「やめる」と「付け替える」。説明は ui.md の文にし、ドラッグの文を出さない。付け替えても動画の冒頭の「どこから来たか」の
// 場面は変わらないので、ボタンの上でそう示す（文は人が決めた、#299）。Esc・「やめる」で閉じ、開く前の「…」へフォーカスが戻る。
// 判断は use-video-reparent.ts
export function VideoReparentDialog(options: VideoReparentOptions) {
  const {
    choices,
    parentId,
    changeParentId,
    time,
    changeTime,
    currentText,
    parentRef,
    timeRef,
    parentError,
    timeError,
    bannerText,
    pending,
    submit,
  } = useVideoReparent(options);
  const { video, onClose } = options;

  return (
    <FormDialog
      open
      title={`「${video.title}」を付け替える`}
      description="どの動画の、どの時刻から切り出したことにするかを選びます。"
      closeDisabled={pending}
      onClose={onClose}
      className="max-w-130"
    >
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        className="flex flex-col gap-4"
      >
        {bannerText === null ? null : (
          <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
        )}
        <p className="flex gap-2 rounded-lg bg-muted p-3 text-label">
          <span className="text-muted-foreground">今</span>
          <span className="font-bold">{currentText}</span>
        </p>
        {choices.length === 0 ? (
          <p className="text-label text-muted-foreground">付け替えられる完了の動画がありません。</p>
        ) : (
          <Select
            ref={parentRef}
            label="付け替え先の動画"
            value={parentId}
            error={parentError}
            onChange={(event) => {
              changeParentId(event.target.value);
            }}
          >
            {choices.map((choice) => (
              <option key={choice.id} value={choice.id}>
                {choice.title}
              </option>
            ))}
          </Select>
        )}
        <div className="max-w-40">
          <TextField
            ref={timeRef}
            label="時刻（分:秒）"
            inputMode="numeric"
            value={time}
            error={timeError}
            onChange={(event) => {
              changeTime(event.target.value);
            }}
          />
        </div>
        <p className="text-label text-muted-foreground">
          冒頭の場面は変わりません。直すときは「手直しする」を使ってください。
        </p>
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={pending} disabled={choices.length === 0}>
            付け替える
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
