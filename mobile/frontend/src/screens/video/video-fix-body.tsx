import { useIsMutating } from "@tanstack/react-query";
import { Button } from "@learning-tree/ui/components/button";
import { requestKeys } from "../../queries/request";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { LoadError } from "../app-shell/load-error";
import { RequestBanner } from "../request/request-banner";
import { useVideoFix } from "./use-video-fix";
import type { VideoFixOptions } from "./use-video-fix";
import { InstructFixSection, VideoFixScenes } from "./video-fix-scenes";

// 読み込み中に並べる欄の数
const skeletonFields = 3;

// 完了の動画の手直し。場面の欄・保存する・直したいことを書いて頼むを、上から1列に並べる
type VideoFixBodyProps = VideoFixOptions & {
  projectId: string;
  // 直したいことを頼んだ後に呼ぶ（動画の画面へ戻る）
  onRequested: () => void;
};

export function VideoFixBody({ projectId, onRequested, ...options }: VideoFixBodyProps) {
  const fix = useVideoFix(options);
  // 頼んでいる間は保存できない（ui.md の「手直し（PCアプリ）」の「頼んでいる間は、閉じる・保存する・頼むを押せない」）
  const requesting = useIsMutating({ mutationKey: requestKeys.create() }) > 0;
  if (fix.status === "pending") {
    return (
      <div className="flex flex-col gap-3">
        {Array.from({ length: skeletonFields }, (_, i) => (
          <Skeleton key={i} className="h-16 w-full" />
        ))}
      </div>
    );
  }
  if (fix.status === "error") {
    return <LoadError error={fix.loadError} onRetry={fix.retry} />;
  }
  return (
    <>
      <p className="text-label text-muted-foreground">
        場面の文字とナレーションの文を直して保存します。ナレーションを直すと、声を作り直します。
      </p>
      <RequestBanner banner={fix.banner} focusRef={fix.bannerRef} />
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void fix.save();
        }}
        className="flex flex-col gap-6"
      >
        <VideoFixScenes fix={fix} />
        <Button type="submit" pending={fix.saving} disabled={fix.saving || requesting}>
          保存する
        </Button>
      </form>
      <InstructFixSection
        projectId={projectId}
        video={options.video}
        unsaved={fix.unsaved}
        saving={fix.saving}
        onStart={fix.clearFailure}
        onFailed={fix.failRequest}
        openQueue={options.openQueue}
        onRequested={onRequested}
      />
    </>
  );
}
