import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import type {
  AppSettingResponse,
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  initialAgent,
  initialTemplateId,
  rootTemplates,
  splitVideoCreateError,
  titleEmptyText,
  titleIsEmpty,
} from "./video-create-fields";
import type { Agent } from "./video-create-fields";
import { VideoAgentField } from "./video-agent-field";
import { VideoInstructionPreview } from "./video-instruction-preview";
import { VideoTemplateField } from "./video-template-field";

// VideoCreateValues は、モーダルで入れて送る値
export type VideoCreateValues = {
  title: string;
  description: string;
  templateId: string;
  agent: Agent;
};

type VideoCreateFormProps = {
  project: ProjectResponse;
  // テンプレートの一覧（選べるのは元の動画用の保存済みだけ）
  templates: readonly TemplateResponse[];
  // 設定の一覧（作成の AI の初めの選択に使う）
  settings: readonly AppSettingResponse[];
  // 送った結果の誤り。無ければ null
  error: unknown;
  // 送っている間。主ボタンを押せなくし、「やめる」でも閉じない
  pending: boolean;
  // 題が入力検査に通ったときだけ呼ぶ
  onSubmit: (values: VideoCreateValues) => void;
  // 題が入力検査に落ちたときに呼ぶ。前に送った結果の誤りを消す
  onInvalid: () => void;
  onCancel: () => void;
};

// モーダルの中身。題・解説する内容の欄、テンプレートと作成の AI を2列に並べた欄、送られる文の例、
// 右寄せの「やめる」と「作成キューに入れる」。欄の誤りは欄の下に、ほかの誤りは欄の上に Banner で出す。
// 開くと題の欄へ移り、誤りは該当の欄へ戻す（ui.md）
export function VideoCreateForm({
  project,
  templates,
  settings,
  error,
  pending,
  onSubmit,
  onInvalid,
  onCancel,
}: VideoCreateFormProps) {
  const choices = rootTemplates(templates);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [templateId, setTemplateId] = useState(() => initialTemplateId(choices, project.defaultRootTemplateId));
  const [agent, setAgent] = useState<Agent>(() => initialAgent(settings));
  const [titleChecked, setTitleChecked] = useState(false);
  const titleRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLTextAreaElement>(null);
  const templateRef = useRef<HTMLSelectElement>(null);
  const agentRef = useRef<HTMLSelectElement>(null);

  useEffect(() => {
    titleRef.current?.focus();
  }, []);

  const { field, fieldText, bannerText } = splitVideoCreateError(error);
  const savedError = (target: typeof field) => (field === target ? fieldText : undefined);
  // 送る前の検査に落ちたときは、中核の答えより先に題の欄の下に出す
  const titleError = titleChecked && titleIsEmpty(title) ? titleEmptyText : savedError("title");

  useEffect(() => {
    const refs = { title: titleRef, description: descriptionRef, template: templateRef, agent: agentRef };
    if (field !== undefined) {
      refs[field].current?.focus();
    }
  }, [field]);

  const selected = choices.find((t) => t.id === templateId);

  const submit = (event: SyntheticEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (titleIsEmpty(title)) {
      setTitleChecked(true);
      onInvalid();
      titleRef.current?.focus();
      return;
    }
    setTitleChecked(false);
    onSubmit({ title, description, templateId, agent });
  };

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-5">
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <TextField
        ref={titleRef}
        label="動画の題"
        value={title}
        error={titleError}
        onChange={(event) => {
          setTitle(event.target.value);
        }}
      />
      <TextArea
        ref={descriptionRef}
        label="解説する内容"
        placeholder="例：bufio.Reader と bufio.Writer の使い分け。io との違いも入れる。"
        value={description}
        error={savedError("description")}
        className="min-h-24"
        onChange={(event) => {
          setDescription(event.target.value);
        }}
      />
      <div className="grid grid-cols-2 gap-3">
        <VideoTemplateField
          ref={templateRef}
          templates={choices}
          value={templateId}
          error={savedError("template")}
          onChange={setTemplateId}
        />
        <VideoAgentField ref={agentRef} value={agent} error={savedError("agent")} onChange={setAgent} />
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
