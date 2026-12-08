import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { ProjectTemplateField } from "./project-template-field";
import { ProjectVoiceField } from "./project-voice-field";
import { useProjectForm } from "./use-project-form";
import type { ProjectFormOptions } from "./use-project-form";

type ProjectFormProps = ProjectFormOptions & {
  // 送っている間。主ボタンを押せなくし、「やめる」でも閉じない
  pending: boolean;
  // 主ボタンの文
  submitLabel: string;
  // 声の欄を出すか。声は作るときだけ選ぶ
  withVoice?: boolean;
  onCancel: () => void;
};

// 作る・直すのモーダルの中身。名前と説明の欄、種類ごとの既定のテンプレートと、作るときは声を2列に並べた欄、
// 右寄せの「やめる」と主ボタン（デザインの ProjectList.dc.html）。名前と説明の欄の例の文もデザインのもの。
// 欄の誤りは欄の下に、ほかの誤りは欄の上に Banner で出す。判断は use-project-form.ts
export function ProjectForm({ pending, submitLabel, withVoice = false, onCancel, ...options }: ProjectFormProps) {
  const {
    values,
    change,
    formRef,
    nameRef,
    descriptionRef,
    rootTemplateRef,
    deriveTemplateRef,
    voiceRef,
    nameError,
    descriptionError,
    rootTemplateError,
    deriveTemplateError,
    voiceError,
    bannerText,
    submit,
  } = useProjectForm(options);

  return (
    <form
      ref={formRef}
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
        ref={nameRef}
        label="名前"
        placeholder="例：Go標準パッケージ"
        value={values.name}
        error={nameError}
        onChange={(event) => {
          change("name")(event.target.value);
        }}
      />
      <TextField
        ref={descriptionRef}
        label="説明（任意）"
        placeholder="例：標準パッケージを1回1つずつ"
        value={values.description}
        error={descriptionError}
        onChange={(event) => {
          change("description")(event.target.value);
        }}
      />
      <div className="grid grid-cols-2 gap-3">
        <ProjectTemplateField
          ref={rootTemplateRef}
          label="元の動画の既定のテンプレート"
          kind="root"
          value={values.defaultRootTemplateId}
          error={rootTemplateError}
          onChange={change("defaultRootTemplateId")}
        />
        <ProjectTemplateField
          ref={deriveTemplateRef}
          label="派生の既定のテンプレート"
          kind="derive"
          value={values.defaultDeriveTemplateId}
          error={deriveTemplateError}
          onChange={change("defaultDeriveTemplateId")}
        />
        {withVoice ? (
          <ProjectVoiceField ref={voiceRef} value={values.voice} error={voiceError} onChange={change("voice")} />
        ) : null}
      </div>
      <div className="flex justify-end gap-3">
        <Button variant="outline" disabled={pending} onClick={onCancel}>
          やめる
        </Button>
        <Button type="submit" pending={pending}>
          {submitLabel}
        </Button>
      </div>
    </form>
  );
}
