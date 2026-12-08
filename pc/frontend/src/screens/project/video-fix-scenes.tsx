import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import type { FixScene, useVideoFix } from "./use-video-fix";
import { remakeVoiceText } from "./use-video-fix";

// 手直しのモーダルの、場面ごとの文字とナレーションの文の欄（ui.md の「手直し（PCアプリ）」の「場面ごとの文字とナレーションの文の一覧」）。
// 判断は use-video-fix.ts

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

export function FixBody({ fix }: { fix: ReturnType<typeof useVideoFix> }) {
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
    <div className="flex max-h-[40vh] flex-col gap-6 overflow-y-auto pr-1">
      {fix.scenes.map((scene) => (
        <FixSceneFields key={scene.sceneId} scene={scene} fix={fix} />
      ))}
    </div>
  );
}
