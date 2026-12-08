import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { useVideoCutForm } from "./use-video-cut-form";
import type { VideoCutFormOptions } from "./use-video-cut-form";
import { formatCutPreview } from "./video-cut-fields";
import { VideoAgentField } from "./video-agent-field";
import { VideoInstructionPreview } from "./video-instruction-preview";
import { VideoModelField } from "./video-model-field";
import { VideoTemplateField } from "./video-template-field";

type VideoCutFormProps = VideoCutFormOptions & {
  // 送っている間。主ボタンを押せなくし、「やめる」でも閉じない
  pending: boolean;
  onCancel: () => void;
};

// モーダルの中身。用語と時刻の欄、テンプレートと作成の AI を2列に並べ、作成の AI の下にモデルを置いた欄、送られる文の例、
// 右寄せの「やめる」と「作成キューに入れる」。欄の誤りは欄の下に、ほかの誤りは欄の上に Banner で出す。
// 判断は use-video-cut-ts
export function VideoCutForm({ pending, onCancel, ...options }: VideoCutFormProps) {
  const { project, parent } = options;
  const {
    choices,
    term,
    changeTerm,
    time,
    changeTime,
    cutTimeMs,
    templateId,
    changeTemplateId,
    agentChoices,
    agent,
    changeAgent,
    modelChoices,
    model,
    changeModel,
    selected,
    termRef,
    timeRef,
    templateRef,
    agentRef,
    modelRef,
    termError,
    timeError,
    templateError,
    agentError,
    modelError,
    bannerText,
    submit,
  } = useVideoCutForm(options);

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
      <div className="grid grid-cols-[1fr_12rem] gap-3">
        <TextField
          ref={termRef}
          label="用語"
          placeholder="例：io.Copy"
          value={term}
          error={termError}
          onChange={(event) => {
            changeTerm(event.target.value);
          }}
        />
        <TextField
          ref={timeRef}
          label="時刻（分:秒）"
          inputMode="numeric"
          value={time}
          error={timeError}
          onChange={(event) => {
            changeTime(event.target.value);
          }}
        />
      </div>
      <div className="grid grid-cols-2 gap-3">
        <VideoTemplateField
          kind="derive"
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
            元の動画の題: parent.title,
            ...(cutTimeMs === null ? {} : { 時刻: formatCutPreview(cutTimeMs) }),
            用語: term.trim(),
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
