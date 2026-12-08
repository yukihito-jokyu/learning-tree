import { useIsMutating } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { requestMutationKeys } from "../../queries/request";
import type { VideoFixOptions } from "./use-video-fix";
import { useVideoFix } from "./use-video-fix";
import { FixBody } from "./video-fix-scenes";
import { InstructFixPlace } from "./video-instruct-fix-section";

// 動画の中身を直すモーダル（ui.md の「手直し（PCアプリ）」）。場面ごとに文字とナレーションの文を欄に並べて保存し、その下で
// 直したいことを書いて作成の AI に頼む。デザインに手直しの画面が無いので、ほかの「…」の操作と同じ FormDialog にした。
// Esc・「やめる」で閉じ、開く前の「…」へフォーカスが戻る。判断は use-video-fix.ts と use-video-instruct-fix.ts。
// 保存している間と頼んでいる間は、閉じる・保存する・頼むを押せない
export function VideoFixDialog({ projectId, ...options }: VideoFixOptions & { projectId: string }) {
  const fix = useVideoFix(options);
  const requesting = useIsMutating({ mutationKey: requestMutationKeys.create }) > 0;
  const { video, onClose } = options;
  const busy = fix.pending || requesting;

  return (
    <FormDialog
      open
      title={`「${video.title}」を手直しする`}
      closeDisabled={busy}
      onClose={onClose}
      className="max-w-160"
    >
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void fix.submit();
        }}
        className="flex flex-col gap-4"
      >
        <p className="text-label text-muted-foreground">
          場面の文字とナレーションの文を直して保存します。ナレーションを直すと、声を作り直します。
        </p>
        {fix.bannerText === null ? null : (
          <Banner kind="destructive" title={fix.bannerText.title} description={fix.bannerText.description} />
        )}
        <FixBody fix={fix} />
        <InstructFixPlace
          projectId={projectId}
          video={video}
          saving={fix.pending}
          unsaved={fix.unsaved}
          onRequested={onClose}
        />
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={busy} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={fix.pending} disabled={fix.status !== "success" || requesting}>
            保存する
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
