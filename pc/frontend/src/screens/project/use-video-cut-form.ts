import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { formatPlayTime } from "./use-video-player";
import { useAgentModel } from "./use-agent-model";
import { focusWhenOpen, initialTemplateId, savedTemplates } from "./video-create-fields";
import type { Agent } from "./video-create-fields";
import { cutTimeError, parseCutInput, splitVideoCutError, termEmptyText, termIsEmpty } from "./video-cut-fields";
import type { VideoCutField } from "./video-cut-fields";

// VideoCutValues は、モーダルで入れて送る値
export type VideoCutValues = {
  term: string;
  cutTimeMs: number;
  templateId: string;
  agent: Agent;
  // 作成の AI のモデル。null は「指定しない（AIの既定）」
  model: string | null;
};

// 切り出し元の動画のうち、モーダルで使うもの
export type CutSource = { title: string; durationMs: number };

export type VideoCutFormOptions = {
  project: ProjectResponse;
  parent: CutSource;
  // 時刻の欄の初めの値（再生している位置。ミリ秒）
  startMs: number;
  // テンプレートの一覧（選べるのは派生用の保存済みだけ）
  templates: readonly TemplateResponse[];
  // 設定の一覧（作成の AI とモデルの初めの選択に使う）
  settings: readonly AppSettingResponse[];
  // 作成の AI とのつながりの一覧（モデルの選択肢に、そのAIの今のモデルの一覧を使う）
  connections: readonly AgentConnectionResponse[];
  // 送った結果の誤り。無ければ null
  error: unknown;
  // 用語と時刻が入力検査に通ったときだけ呼ぶ。中核が欄の誤りを返したら、誤りを描いてからその欄を返す。ほかは undefined
  onSubmit: (values: VideoCutValues) => Promise<VideoCutField | undefined>;
  // 用語か時刻が入力検査に落ちたときに呼ぶ。前に送った結果の誤りを消す
  onInvalid: () => void;
};

// ここから切り出すモーダルの中身の判断。欄の値と初めの選択、送る前の用語と時刻の検査、誤りを欄の下と Banner に分けること、
// フォーカスの行き先を持つ。開くと用語の欄へ移り、誤りは該当の欄へ戻す（ui.md）
export function useVideoCutForm({
  project,
  parent,
  startMs,
  templates,
  settings,
  connections,
  error,
  onSubmit,
  onInvalid,
}: VideoCutFormOptions) {
  const choices = savedTemplates(templates, "derive");
  const [term, setTerm] = useState("");
  const [time, setTime] = useState(() => formatPlayTime(startMs));
  const [templateId, setTemplateId] = useState(() => initialTemplateId(choices, project.defaultDeriveTemplateId));
  const { agentChoices, agent, changeAgent, modelChoices, model, changeModel, sentModel } = useAgentModel(
    settings,
    connections,
  );
  // 送る前の検査をしたか。した後は、直すたびに欄の下の文を直す
  const [checked, setChecked] = useState(false);
  const termInput = useRef<HTMLInputElement | null>(null);
  const timeRef = useRef<HTMLInputElement>(null);
  const templateRef = useRef<HTMLSelectElement>(null);
  const agentRef = useRef<HTMLInputElement>(null);
  const modelRef = useRef<HTMLSelectElement>(null);

  // 用語の欄に付ける ref。開いたときに用語の欄へ移す。同じ関数のままにして、描き直すたびにフォーカスを奪わないようにする
  const termRef = useCallback((element: HTMLInputElement | null) => {
    termInput.current = element;
    if (element !== null) {
      focusWhenOpen(element);
    }
  }, []);

  const { field, fieldText, bannerText } = splitVideoCutError(error);
  const savedError = (target: VideoCutField) => (field === target ? fieldText : undefined);
  const termError = checked && termIsEmpty(term) ? termEmptyText : undefined;
  const timeError = checked ? (cutTimeError(time, parent.durationMs) ?? undefined) : undefined;
  const cutTimeMs = parseCutInput(time);

  // 送る。form の既定の送信を止めるのは部品
  const submit = async () => {
    const badTerm = termIsEmpty(term);
    if (badTerm || cutTimeError(time, parent.durationMs) !== null || cutTimeMs === null) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから、上の欄から先に移す
      flushSync(() => {
        setChecked(true);
        onInvalid();
      });
      (badTerm ? termInput : timeRef).current?.focus();
      return;
    }
    setChecked(false);
    const failed = await onSubmit({ term, cutTimeMs, templateId, agent, model: sentModel });
    const refs = { term: termInput, time: timeRef, template: templateRef, agent: agentRef, model: modelRef };
    if (failed !== undefined) {
      refs[failed].current?.focus();
    }
  };

  return {
    choices,
    term,
    changeTerm: setTerm,
    time,
    changeTime: setTime,
    // 送られる文の例に使う時刻。形が違えば null
    cutTimeMs,
    templateId,
    changeTemplateId: setTemplateId,
    agentChoices,
    agent,
    changeAgent,
    modelChoices,
    model,
    changeModel,
    // 選んでいるテンプレート。選べるものが無ければ undefined
    selected: choices.find((t) => t.id === templateId),
    termRef,
    timeRef,
    templateRef,
    agentRef,
    modelRef,
    // 送る前の検査に落ちたときは、中核の答えより先に欄の下に出す
    termError: termError ?? savedError("term"),
    timeError: timeError ?? savedError("time"),
    templateError: savedError("template"),
    agentError: savedError("agent"),
    modelError: savedError("model"),
    bannerText,
    submit,
  };
}
