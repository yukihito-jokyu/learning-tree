import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { TextField } from "@learning-tree/ui/components/text-field";
import type { VideoRenameOptions } from "./use-video-rename";
import { useVideoRename } from "./use-video-rename";

// 動画の題を変えるモーダル（デザインの BandMapD.dc.html の「名前を変える」）。Esc・「やめる」で閉じ、開く前の「…」へ
// フォーカスが戻る（ui.md の「動画のメニュー」）。判断は use-video-rename.ts
export function VideoRenameDialog(options: VideoRenameOptions) {
  const { title, changeTitle, titleRef, titleError, bannerText, pending, submit } = useVideoRename(options);
  const { onClose } = options;

  return (
    <FormDialog open title="名前を変える" closeDisabled={pending} onClose={onClose} className="max-w-110">
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        className="flex flex-col gap-5"
      >
        {bannerText === null ? null : (
          <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
        )}
        <TextField
          ref={titleRef}
          label="動画の題"
          value={title}
          error={titleError}
          onChange={(event) => {
            changeTitle(event.target.value);
          }}
        />
        <p className="text-label text-muted-foreground">
          マップと派生の「どこから来たか」の表示が新しい題に変わります。動画の中に書かれた文字は変わりません。
        </p>
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={pending}>
            変える
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
