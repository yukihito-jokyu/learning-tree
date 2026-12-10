import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import type {
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { useCreateRequestMutation } from "../../queries/request";
import { checkRequest, requestBody, requestErrors } from "./request-check";
import type { AgentChoice, CheckTarget, DeriveParent, RequestBody, RequestValues } from "./request-check";
import { closeRequestSent, updateRequestDraft, useRequestDraft } from "./request-draft";
import type { RequestDraft } from "./request-draft";
import { pcAnswered, splitRequestError } from "./request-errors";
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

// フォーカスを移す先。誤りの欄と、PC の断りを示す帯
type FocusTarget = CheckTarget | "banner";

// 誤りを描いてから移り、読み上げに誤りの文を結ぶ（pc-implement の rules 10.10）
function focusAfter(update: () => void, target: HTMLElement | null | undefined) {
  flushSync(update);
  target?.focus();
}

// 書きかけの一部を変える
function patchDraft(patch: Partial<RequestDraft>) {
  updateRequestDraft((current) => ({ ...current, ...patch }));
}

// 頼む画面のフォームの判断。欄の値と初めの選択、送る前の題・用語・時刻の検査、誤りを欄の下と帯に分けること、
// client_request_id、フォーカスの行き先、送った後の表示を持つ（ui.md の「スマホアプリ 頼む」）。入れた値・送りかけ・
// 送った後の表示は、画面を離れても残るよう書きかけ（request-draft.ts）に持つ
export function useRequestForm({ kind, project, parent, templates }: RequestFormOptions) {
  // pickedTemplateId は選び直したテンプレート。選んでいないか、種類を変えて一覧に無くなったら、初めの選択に戻る
  const { values, pickedTemplateId, agent, pending, sent } = useRequestDraft();
  // 送る前の検査をしたか。した後は、直すたびに欄の下の文を直す
  const [checked, setChecked] = useState(false);
  const [failure, setFailure] = useState<unknown>(null);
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
    updateRequestDraft((current) => ({ ...current, values: { ...current.values, [key]: value } }));
    changed();
  };

  // 答えが来るまでは、中身を変えても前と同じ client_request_id で送る。PC が前の依頼を探した後に断ったら、次は作り直す。
  // その値で送った中身を覚えておき、PC が前の依頼を返したとき（duplicate）に、今の中身がどれとも同じかを見る
  const send = async (body: RequestBody, title: string) => {
    const key = JSON.stringify(body);
    const current = pending ?? { clientRequestId: newClientRequestId(), bodies: [] };
    const sending = { ...current, bodies: current.bodies.includes(key) ? current.bodies : [...current.bodies, key] };
    patchDraft({ pending: sending });
    let created;
    try {
      created = await mutation.mutateAsync({ ...body, clientRequestId: sending.clientRequestId });
    } catch (error_) {
      if (pcAnswered(error_)) {
        patchDraft({ pending: null });
      }
      const { field } = splitRequestError(error_);
      focusAfter(
        () => {
          setFailure(error_);
        },
        targets.current[field ?? "banner"],
      );
      return;
    }
    setFailure(null);
    patchDraft({
      pending: null,
      // 前の依頼が入っていても、送った中身がどれも今と同じなら、入ったのは今の中身なので、ふつうに送れたと示す
      sent: {
        title,
        duplicate: created?.duplicate === true && sending.bodies.some((b) => b !== key),
        requestId: created?.requestId ?? "",
      },
    });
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
    const body = requestBody({ kind, values, projectId: project?.id ?? "", parent, templateId, agent });
    await send(body, (kind === "root" ? values.title : values.term).trim());
  };

  // 続けて頼む。プロジェクト・種類・テンプレート・AI は残し、入れた文と時刻を空ける（前の依頼が入っていたときは残す。closeRequestSent）
  const again = () => {
    closeRequestSent();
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
      patchDraft({ pickedTemplateId: value });
      changed();
    },
    agent,
    changeAgent: (value: AgentChoice) => {
      patchDraft({ agent: value });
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
