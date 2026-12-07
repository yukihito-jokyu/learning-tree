import { useId } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import type { VideoExportOptions } from "./use-video-export";
import { exportFormats, useVideoExport } from "./use-video-export";

// 動画を書き出すモーダル（デザインの BandMapD.dc.html の「書き出す」）。Esc・「やめる」で閉じ、開く前の「…」へ
// フォーカスが戻る（ui.md の「動画のメニュー」）。デザインの「保存先」は ui.md と設計書に無いので作らない
// （書き出したファイルは動画のフォルダの out/ に置く）。判断は use-video-export.ts
export function VideoExportDialog(options: VideoExportOptions) {
  const { formats, toggle, firstFormatRef, formatsError, bannerText, pending, submit } = useVideoExport(options);
  const { video, onClose } = options;
  const id = useId();
  const errorId = `${id}-formats-error`;

  return (
    <FormDialog
      open
      title={`「${video.title}」を書き出す`}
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
        <p className="text-label text-muted-foreground">
          動画のHTMLから、ファイルに書き出します。作成キューに入り、終わったらお知らせします。
        </p>
        {bannerText === null ? null : (
          <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
        )}
        <fieldset className="flex min-w-0 flex-col" aria-describedby={formatsError === undefined ? undefined : errorId}>
          <legend className="mb-1 text-caption font-bold text-foreground">書き出す形式</legend>
          {exportFormats.map((format, index) => (
            <label key={format.value} className="flex min-h-11 w-fit items-start gap-3 py-2.5 text-body">
              <input
                ref={index === 0 ? firstFormatRef : undefined}
                type="checkbox"
                // 名前は形式の名前だけにし、下の短い説明は説明として読ませる（Radio と同じ）
                aria-labelledby={`${id}-${format.value}-label`}
                aria-describedby={`${id}-${format.value}-description`}
                className="mt-0.5 size-5 shrink-0 accent-primary"
                checked={formats.includes(format.value)}
                onChange={() => {
                  toggle(format.value);
                }}
              />
              <span className="flex flex-col gap-0.5">
                <span id={`${id}-${format.value}-label`}>{format.label}</span>
                <span id={`${id}-${format.value}-description`} className="text-caption text-muted-foreground">
                  {format.description}
                </span>
              </span>
            </label>
          ))}
        </fieldset>
        {formatsError === undefined ? null : <FieldError id={errorId} message={formatsError} />}
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={pending}>
            書き出す
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
