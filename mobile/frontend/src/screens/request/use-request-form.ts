import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import type {
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { useCreateRequestMutation } from "../../queries/request";
import { checkRequest, emptyValues, requestBody, requestErrors } from "./request-check";
import type { AgentChoice, CheckTarget, DeriveParent, RequestBody, RequestValues } from "./request-check";
import { splitRequestError } from "./request-errors";
import { initialTemplateId, newClientRequestId } from "./request-fields";
import type { RequestKind } from "./request-fields";
import { cutTimeError, parseCutInput } from "./request-time";

export type RequestFormOptions = {
  kind: RequestKind;
  // 選んでいるプロジェクト
  project: ProjectResponse | undefined;
  // 派生の切り出し元。元の動画では使わない
  parent: DeriveParent | undefined;
  // この種類の保存済みのテンプレート
  templates: readonly TemplateResponse[];
};

// 送った後に示す依頼の題（元の動画は題、派生は用語。PC が仮の題にするのと同じ）
export type SentRequest = { title: string };

// 送りかけている依頼。中身が同じあいだは同じ client_request_id で送り直す（答えが分からなかったときに、PC が同じ依頼を
// 返して2つ入らないようにする。設計書の「作成キューに入れる依頼を作る」の再送）。中身を変えたら新しく作る（作業役の案
// （人の確認待ち、#77））
type Pending = { key: string; clientRequestId: string };

// フォーカスを移す先。誤りの欄と、PC の断りを示す帯
type FocusTarget = CheckTarget | "banner";

// 誤りを描いてから移り、読み上げに誤りの文を結ぶ（pc-implement の rules 10.10）
function focusAfter(update: () => void, target: HTMLElement | null | undefined) {
  flushSync(update);
  target?.focus();
}

// 頼む画面のフォームの判断。欄の値と初めの選択、送る前の題・用語・時刻の検査、誤りを欄の下と帯に分けること、
// client_request_id、フォーカスの行き先、送った後の表示を持つ（ui.md の「スマホアプリ 頼む」）
export function useRequestForm({ kind, project, parent, templates }: RequestFormOptions) {
  const [values, setValues] = useState<RequestValues>(emptyValues);
  // 選び直したテンプレート。選んでいないか、種類を変えて一覧に無くなったら、初めの選択に戻る
  const [pickedTemplateId, setPickedTemplateId] = useState<string | null>(null);
  const [agent, setAgent] = useState<AgentChoice>("");
  // 送る前の検査をしたか。した後は、直すたびに欄の下の文を直す
  const [checked, setChecked] = useState(false);
  const [failure, setFailure] = useState<unknown>(null);
  const [pending, setPending] = useState<Pending | null>(null);
  const [sent, setSent] = useState<SentRequest>();
  const mutation = useCreateRequestMutation();
  const targets = useRef<Partial<Record<FocusTarget, HTMLElement | null>>>({});

  const templateId =
    pickedTemplateId !== null && templates.some((t) => t.id === pickedTemplateId)
      ? pickedTemplateId
      : initialTemplateId(templates, project, kind);
  const errors = requestErrors(checked ? checkRequest(kind, values, parent) : [], failure);

  // 入れ直したら、前に断られた文は消す
  const changed = () => {
    setFailure(null);
  };
  const changeValue = (key: keyof RequestValues) => (value: string) => {
    setValues((current) => ({ ...current, [key]: value }));
    changed();
  };

  const send = async (body: RequestBody) => {
    const key = JSON.stringify(body);
    const clientRequestId = pending?.key === key ? pending.clientRequestId : newClientRequestId();
    setPending({ key, clientRequestId });
    try {
      await mutation.mutateAsync({ ...body, clientRequestId });
    } catch (error_) {
      const { field } = splitRequestError(error_);
      focusAfter(
        () => {
          setFailure(error_);
        },
        targets.current[field ?? "banner"],
      );
      return;
    }
    setPending(null);
    setFailure(null);
    setSent({ title: (kind === "root" ? values.title : values.term).trim() });
  };

  const submit = async () => {
    const first = checkRequest(kind, values, parent).at(0);
    if (first !== undefined) {
      focusAfter(() => {
        setChecked(true);
        setFailure(null);
      }, targets.current[first[0]]);
      return;
    }
    setChecked(false);
    await send(requestBody({ kind, values, projectId: project?.id ?? "", parent, templateId, agent }));
  };

  // 続けて頼む。プロジェクト・種類・テンプレート・AI は残し、入れた文と時刻を空ける
  const again = () => {
    setSent(undefined);
    setValues(emptyValues);
    setChecked(false);
  };

  // 誤りのときにフォーカスを移す先に付ける ref
  const refOf = (target: FocusTarget) => (element: HTMLElement | null) => {
    targets.current[target] = element;
  };

  return {
    ...values,
    changeTitle: changeValue("title"),
    changeDescription: changeValue("description"),
    changeTerm: changeValue("term"),
    changeTime: changeValue("time"),
    // 時刻の欄の値が切り出せるなら、そのミリ秒（切り出し元の帯の印に使う）
    cutTimeMs:
      parent !== undefined && cutTimeError(values.time, parent.durationMs) === null ? parseCutInput(values.time) : null,
    templateId,
    changeTemplateId: (value: string) => {
      setPickedTemplateId(value);
      changed();
    },
    agent,
    changeAgent: (value: AgentChoice) => {
      setAgent(value);
      changed();
    },
    errors,
    refOf,
    submit,
    pending: mutation.isPending,
    sent,
    again,
  };
}
