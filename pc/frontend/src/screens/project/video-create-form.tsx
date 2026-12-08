import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import { useVideoCreateForm } from "./use-video-create-form";
import type { VideoCreateFormOptions } from "./use-video-create-form";
import { VideoAgentField } from "./video-agent-field";
import { VideoInstructionPreview } from "./video-instruction-preview";
import { VideoModelField } from "./video-model-field";
import { VideoTemplateField } from "./video-template-field";

type VideoCreateFormProps = VideoCreateFormOptions & {
  // 送っている間。主ボタンを押せなくし、「やめる」でも閉じない
  pending: boolean;
  onCancel: () => void;
};

// モーダルの中身。題・解説する内容の欄、テンプレートと作成の AI を2列に並べ、作成の AI の下にモデルを置いた欄、送られる文の例、
// 右寄せの「やめる」と「作成キューに入れる」。欄の誤りは欄の下に、ほかの誤りは欄の上に Banner で出す。
// 判断は use-video-create-form.ts
export function VideoCreateForm({ pending, onCancel, ...options }: VideoCreateFormProps) {
  const { project } = options;
  const {
    choices,
    title,
    changeTitle,
    description,
    changeDescription,
    templateId,
    changeTemplateId,
    agentChoices,
    agent,
    changeAgent,
    modelChoices,
    model,
    changeModel,
    selected,
    titleRef,
    descriptionRef,
    templateRef,
    agentRef,
    modelRef,
    titleError,
    descriptionError,
    templateError,
    agentError,
    modelError,
    bannerText,
    submit,
  } = useVideoCreateForm(options);

  return (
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
      <TextArea
        ref={descriptionRef}
        label="解説する内容"
        placeholder="例：bufio.Reader と bufio.Writer の使い分け。io との違いも入れる。"
        value={description}
        error={descriptionError}
        className="min-h-24"
        onChange={(event) => {
          changeDescription(event.target.value);
        }}
      />
      <div className="grid grid-cols-2 gap-3">
        <VideoTemplateField
          kind="root"
          ref={templateRef}
          templates={choices}
          value={templateId}
          error={templateError}
          onChange={changeTemplateId}
        />
        <VideoAgentField
          ref={agentRef}
          options={agentChoices}
          value={agent}
          error={agentError}
          onChange={changeAgent}
        />
        <div className="col-start-2">
          <VideoModelField
            ref={modelRef}
            choices={modelChoices}
            value={model}
            error={modelError}
            onChange={changeModel}
          />
        </div>
      </div>
      {selected === undefined ? null : (
        <VideoInstructionPreview
          body={selected.body}
          values={{
            動画の題: title.trim(),
            解説する内容: description,
            長さ: selected.lengthLabel,
            プロジェクト名: project.name,
          }}
        />
      )}
      <div className="flex justify-end gap-3">
        <Button variant="outline" disabled={pending} onClick={onCancel}>
          やめる
        </Button>
        <Button type="submit" pending={pending} disabled={selected === undefined}>
          作成キューに入れる
        </Button>
      </div>
    </form>
  );
}
