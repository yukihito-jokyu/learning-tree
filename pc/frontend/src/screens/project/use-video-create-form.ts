import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentModels } from "../../agent-connection";
import { chosenModel, defaultModel, requestModelChoices } from "../../agent-models";
import {
  initialAgent,
  initialTemplateId,
  rootTemplates,
  splitVideoCreateError,
  titleEmptyText,
  titleIsEmpty,
} from "./video-create-fields";
import type { Agent, VideoCreateField } from "./video-create-fields";

// VideoCreateValues は、モーダルで入れて送る値
export type VideoCreateValues = {
  title: string;
  description: string;
  templateId: string;
  agent: Agent;
  // 作成の AI のモデル。null は「指定しない（AIの既定）」
  model: string | null;
};

export type VideoCreateFormOptions = {
  project: ProjectResponse;
  // テンプレートの一覧（選べるのは元の動画用の保存済みだけ）
  templates: readonly TemplateResponse[];
  // 設定の一覧（作成の AI とモデルの初めの選択に使う）
  settings: readonly AppSettingResponse[];
  // 作成の AI とのつながりの一覧（モデルの選択肢に、そのAIの今のモデルの一覧を使う）
  connections: readonly AgentConnectionResponse[];
  // 送った結果の誤り。無ければ null
  error: unknown;
  // 題が入力検査に通ったときだけ呼ぶ。中核が欄の誤りを返したら、誤りを描いてからその欄を返す。ほかは undefined
  onSubmit: (values: VideoCreateValues) => Promise<VideoCreateField | undefined>;
  // 題が入力検査に落ちたときに呼ぶ。前に送った結果の誤りを消す
  onInvalid: () => void;
};

// 動画を作るモーダルの中身の判断。欄の値と初めの選択、送る前の題の検査、誤りを欄の下と Banner に分けること、
// フォーカスの行き先を持つ。開くと題の欄へ移り、誤りは該当の欄へ戻す（ui.md）
export function useVideoCreateForm({
  project,
  templates,
  settings,
  connections,
  error,
  onSubmit,
  onInvalid,
}: VideoCreateFormOptions) {
  const choices = rootTemplates(templates);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [templateId, setTemplateId] = useState(() => initialTemplateId(choices, project.defaultRootTemplateId));
  const [agent, setAgent] = useState<Agent>(() => initialAgent(settings));
  // モデルの初めの選択は、選んだ AI の設定の既定（ui.md）。空は「指定しない」
  const [pickedModel, setPickedModel] = useState(() => defaultModel(settings, initialAgent(settings)));
  const [titleChecked, setTitleChecked] = useState(false);
  const titleInput = useRef<HTMLInputElement | null>(null);
  const descriptionRef = useRef<HTMLTextAreaElement>(null);
  const templateRef = useRef<HTMLSelectElement>(null);
  const agentRef = useRef<HTMLSelectElement>(null);
  const modelRef = useRef<HTMLSelectElement>(null);
  // 選択肢は、選んだ AI の今の一覧から描くたびに作る。一覧が変わって選んだ値が無くなれば「指定しない」にする
  const modelChoices = requestModelChoices(agentModels(connections, agent), defaultModel(settings, agent));
  const model = chosenModel(modelChoices, pickedModel);

  // AI を変えたら、モデルをそのAIの既定に戻す（ui.md）
  const changeAgent = (next: Agent) => {
    setAgent(next);
    setPickedModel(defaultModel(settings, next));
  };

  // 題の欄に付ける ref。モーダルはテンプレートと設定を読み込んでから欄を出すので、読み込み済みなら閉じた dialog の中に、
  // 読み込みを待ったなら開いた dialog の中に欄が付く。閉じた dialog の中の欄はまだフォーカスできないので、autofocus を付けて
  // showModal に移させる。開いた dialog の中ならここで移す。同じ関数のままにして、描き直すたびにフォーカスを奪わないようにする
  const titleRef = useCallback((element: HTMLInputElement | null) => {
    titleInput.current = element;
    if (element === null) {
      return;
    }
    if (element.closest("dialog")?.open === true) {
      element.focus();
    } else {
      element.setAttribute("autofocus", "");
    }
  }, []);

  const { field, fieldText, bannerText } = splitVideoCreateError(error);
  const savedError = (target: VideoCreateField) => (field === target ? fieldText : undefined);

  // 送る。form の既定の送信を止めるのは部品
  const submit = async () => {
    if (titleIsEmpty(title)) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setTitleChecked(true);
        onInvalid();
      });
      titleInput.current?.focus();
      return;
    }
    setTitleChecked(false);
    const failed = await onSubmit({ title, description, templateId, agent, model: model === "" ? null : model });
    const refs = {
      title: titleInput,
      description: descriptionRef,
      template: templateRef,
      agent: agentRef,
      model: modelRef,
    };
    if (failed !== undefined) {
      refs[failed].current?.focus();
    }
  };

  return {
    choices,
    title,
    changeTitle: setTitle,
    description,
    changeDescription: setDescription,
    templateId,
    changeTemplateId: setTemplateId,
    agent,
    changeAgent,
    modelChoices,
    model,
    changeModel: setPickedModel,
    // 選んでいるテンプレート。選べるものが無ければ undefined
    selected: choices.find((t) => t.id === templateId),
    titleRef,
    descriptionRef,
    templateRef,
    agentRef,
    modelRef,
    // 送る前の検査に落ちたときは、中核の答えより先に題の欄の下に出す
    titleError: titleChecked && titleIsEmpty(title) ? titleEmptyText : savedError("title"),
    descriptionError: savedError("description"),
    templateError: savedError("template"),
    agentError: savedError("agent"),
    modelError: savedError("model"),
    bannerText,
    submit,
  };
}
