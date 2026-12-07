import type * as React from "react";
import type { Ref } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import type { useVoiceCreate } from "./use-voice-create";
import { sampleText } from "./use-voice-create";

// フックの返り値のうち、ref を除いたもの（ref は部品へ別に渡す）
type Create = Omit<
  ReturnType<typeof useVoiceCreate>,
  "mountedRef" | "statusRef" | "sampleButtonRef" | "nameInputRef" | "createButtonRef"
>;

// 「読み上げる文の例」と、その文を「話した内容」に入れるボタン
export function SampleText({ onFill }: { onFill: () => void }) {
  return (
    <div className="flex flex-col gap-2 rounded-lg bg-background px-4 py-3.5">
      <span className="text-caption font-bold">読み上げる文の例</span>
      <p className="text-body">{sampleText}</p>
      <Button variant="outline" className="self-start" onClick={onFill}>
        この文を「話した内容」に入れる
      </Button>
    </div>
  );
}

type VoiceCreateFormProps = {
  create: Create;
  nameInputRef: Ref<HTMLInputElement>;
  createButtonRef: Ref<HTMLButtonElement>;
  // 読み上げる文の例
  sample: React.ReactNode;
  // 録音の行
  children: React.ReactNode;
};

// 声を作る前の入力。そろうまで「声を作る」を押せなくし、足りないものを横に出す
export function VoiceCreateForm({ create, nameInputRef, createButtonRef, sample, children }: VoiceCreateFormProps) {
  return (
    <>
      {sample}
      {children}
      <div className="flex flex-col gap-1">
        <TextArea
          label="話した内容"
          rows={3}
          className="min-h-24"
          value={create.transcript}
          placeholder="録音で話した言葉を、そのとおりに書きます"
          maxLength={500}
          onChange={(event) => {
            create.changeTranscript(event.currentTarget.value);
          }}
        />
        <span className="text-caption text-muted-foreground">
          言い直しや言い間違いも、話したとおりに書くと声が似ます。
        </span>
      </div>
      <div className="flex max-w-90 flex-col gap-1">
        <TextField
          ref={nameInputRef}
          label="声の名前"
          value={create.name}
          placeholder="例:my-voice"
          error={create.nameError?.description}
          onChange={(event) => {
            create.changeName(event.currentTarget.value);
          }}
        />
        {create.nameError === null ? (
          <span className="text-caption text-muted-foreground">英数字・-・_ で 40 文字まで</span>
        ) : null}
      </div>
      <label className="flex min-h-11 w-fit items-start gap-3 py-2.5 text-body">
        <input
          type="checkbox"
          className="mt-1 size-5 shrink-0 accent-primary"
          checked={create.consent}
          onChange={create.toggleConsent}
        />
        この録音は自分の声か、本人から使う許可を得た声です
      </label>
      {create.banner === null ? null : (
        <Banner kind="destructive" title={create.banner.title} description={create.banner.description} />
      )}
      <div className="flex flex-wrap items-center gap-3.5">
        <Button ref={createButtonRef} disabled={!create.canCreate} onClick={create.create}>
          声を作る
        </Button>
        <span className="text-caption text-muted-foreground">{create.hint}</span>
      </div>
    </>
  );
}

// 作っている間と、作り終えた後
type VoiceCreateResultProps = {
  create: Create;
  statusRef: Ref<HTMLOutputElement>;
  sampleButtonRef: Ref<HTMLButtonElement>;
};

export function VoiceCreateResult({ create, statusRef, sampleButtonRef }: VoiceCreateResultProps) {
  const { state } = create;
  if (state.kind === "creating") {
    return (
      <output
        ref={statusRef}
        tabIndex={-1}
        className="flex items-center gap-3.5 rounded-lg bg-background p-4.5 outline-none"
      >
        <LoaderCircleIcon aria-hidden="true" className="size-6 shrink-0 animate-spin text-muted-foreground" />
        <span className="flex flex-col gap-0.5">
          <span className="text-body font-bold">声「{state.name}」を作っています</span>
          <span className="text-caption text-muted-foreground">
            確認の文を読ませています。約1分かかります。作っている間も、ほかの画面を使えます。
          </span>
        </span>
      </output>
    );
  }
  if (state.kind !== "created") {
    return null;
  }
  return (
    <>
      <Banner
        kind="success"
        title={`声「${state.name}」を作りました`}
        description="確認の文を聞いて、似ているか確かめてください。似ていなければ、録り直して作り直せます。"
      />
      {create.banner === null ? null : (
        <Banner kind="destructive" title={create.banner.title} description={create.banner.description} />
      )}
      <div className="flex flex-wrap gap-2.5">
        <Button ref={sampleButtonRef} variant="outline" onClick={create.playSample}>
          <PlayIcon />
          確認の文を聞く
        </Button>
        <Button variant="outline" aria-busy={create.savingDefault ? true : undefined} onClick={create.makeDefault}>
          既定の声にする
        </Button>
        <Button variant="outline" onClick={create.again}>
          別の声を作る
        </Button>
      </div>
    </>
  );
}
