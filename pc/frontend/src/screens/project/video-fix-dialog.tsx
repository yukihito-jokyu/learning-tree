import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import type { FixScene, VideoFixOptions } from "./use-video-fix";
import { remakeVoiceText, useVideoFix } from "./use-video-fix";

function FixSceneFields({ scene, fix }: { scene: FixScene; fix: ReturnType<typeof useVideoFix> }) {
  return (
    <section aria-label={scene.label} className="flex flex-col gap-3">
      <div className="flex items-baseline justify-between gap-3">
        <h3 className="text-body font-bold">{scene.label}</h3>
        {scene.remakesVoice ? <p className="text-caption text-muted-foreground">{remakeVoiceText}</p> : null}
      </div>
      {scene.fields.map((field) =>
        field.multiline ? (
          <TextArea
            key={field.key}
            ref={fix.fieldRef(field.key)}
            label={field.label}
            value={field.value}
            error={field.error}
            className="font-mono"
            onChange={(event) => {
              fix.change(field.key, event.target.value);
            }}
          />
        ) : (
          <TextField
            key={field.key}
            ref={fix.fieldRef(field.key)}
            label={field.label}
            value={field.value}
            error={field.error}
            onChange={(event) => {
              fix.change(field.key, event.target.value);
            }}
          />
        ),
      )}
    </section>
  );
}

function FixBody({ fix }: { fix: ReturnType<typeof useVideoFix> }) {
  if (fix.status === "pending") {
    return <Skeleton className="h-40 w-full" />;
  }
  if (fix.loadErrorText !== null) {
    return (
      <ErrorState
        icon={<CircleAlertIcon className="size-8" />}
        title={fix.loadErrorText.title}
        description={fix.loadErrorText.description}
        onRetry={fix.retry}
      />
    );
  }
  return (
    <div className="flex max-h-[60vh] flex-col gap-6 overflow-y-auto pr-1">
      {fix.scenes.map((scene) => (
        <FixSceneFields key={scene.sceneId} scene={scene} fix={fix} />
      ))}
    </div>
  );
}

// 動画の中身を画面で直すモーダル（ui.md の「手直し（PCアプリ）」）。場面ごとに文字とナレーションの文を欄に並べる。
// デザインに手直しの画面が無いので、ほかの「…」の操作と同じ FormDialog にした。Esc・「やめる」で閉じ、開く前の「…」へ
// フォーカスが戻る。指示での手直し（直したいことの入力・頼む）は #60 で足す。判断は use-video-fix.ts
export function VideoFixDialog(options: VideoFixOptions) {
  const fix = useVideoFix(options);
  const { video, onClose } = options;

  return (
    <FormDialog
      open
      title={`「${video.title}」を手直しする`}
      closeDisabled={fix.pending}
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
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={fix.pending} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={fix.pending} disabled={fix.status !== "success"}>
            保存する
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
