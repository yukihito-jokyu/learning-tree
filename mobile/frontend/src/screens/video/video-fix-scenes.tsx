import { Button } from "@learning-tree/ui/components/button";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import type { useVideoFix } from "./use-video-fix";
import { useVideoInstructFix } from "./use-video-instruct-fix";
import type { InstructFixOptions } from "./use-video-instruct-fix";
import type { FixScene } from "./video-fix-fields";
import { remakeVoiceText } from "./video-fix-fields";

type Fix = ReturnType<typeof useVideoFix>;

// 手直しの画面の、場面ごとの文字とナレーションの文の欄（ui.md の「手直し（PCアプリ）」の「場面ごとの文字とナレーションの文の一覧」）。
// 判断は use-video-fix.ts
function FixSceneFields({ scene, fix }: { scene: FixScene; fix: Fix }) {
  return (
    <section aria-label={scene.label} className="flex flex-col gap-3">
      <div className="flex items-baseline justify-between gap-3">
        <h2 className="text-body font-bold">{scene.label}</h2>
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
            className={field.code ? "font-mono" : "min-h-24"}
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

export function VideoFixScenes({ fix }: { fix: Fix }) {
  return (
    <>
      {fix.scenes.map((scene) => (
        <FixSceneFields key={scene.sceneId} scene={scene} fix={fix} />
      ))}
    </>
  );
}

type InstructFixSectionProps = InstructFixOptions & {
  // 保存している間は頼めない
  saving: boolean;
};

// 直したいことを書いて頼む欄（ui.md の「手直し（PCアプリ）」の「直したいことの入力」「頼む」。スマホにはモデルの選択を置かない）。
// 依頼の AI は PC の設定の既定なので、AI の名前の代わりに「PCの設定の既定のAI」と書く。判断は use-video-instruct-fix.ts
export function InstructFixSection({ saving, ...options }: InstructFixSectionProps) {
  const { instruction, changeInstruction, instructionRef, instructionError, blockedText, requesting, request } =
    useVideoInstructFix(options);
  return (
    <section aria-labelledby="instruct-fix-heading" className="flex flex-col gap-3 border-t border-border pt-4">
      <div className="flex flex-col gap-1">
        <h2 id="instruct-fix-heading" className="text-body font-bold">
          直したいことを書いて頼む
        </h2>
        <p className="text-caption text-muted-foreground">
          PCの設定の既定のAIが動画を直します。作成キューに入り、終わると動画が変わります。
        </p>
      </div>
      <TextArea
        ref={instructionRef}
        label="直したいこと"
        value={instruction}
        error={instructionError}
        placeholder="例：2つ目の場面の図を大きくし、説明を短くしてください。"
        onChange={(event) => {
          changeInstruction(event.target.value);
        }}
      />
      <Button
        variant="outline"
        pending={requesting}
        disabled={saving || blockedText !== null}
        aria-describedby={blockedText === null ? undefined : "instruct-fix-blocked"}
        onClick={() => {
          void request();
        }}
      >
        頼む
      </Button>
      {blockedText === null ? null : (
        <p id="instruct-fix-blocked" className="text-caption text-muted-foreground">
          {blockedText}
        </p>
      )}
    </section>
  );
}
