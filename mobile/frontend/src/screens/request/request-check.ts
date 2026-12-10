import type { CreateRequestRequest } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { splitRequestError } from "./request-errors";
import type { RequestBanner, RequestField } from "./request-errors";
import type { RequestKind } from "./request-fields";
import { cutTimeError, parseCutInput, termEmptyText, titleEmptyText } from "./request-time";

// 頼む画面のフォームの、送る前の検査と、送る中身を作る

// 欄に入れた文
export type RequestValues = { title: string; description: string; term: string; time: string };

export const emptyValues: RequestValues = { title: "", description: "", term: "", time: "" };

// 作成の AI の選択。空は「PCの既定」で、agent を null で送る（ui.md の「作成のAIの選択（初めはPCの既定）」）
export type AgentChoice = "" | "claude_code" | "codex";

// 派生の切り出し元の動画のうち、フォームで使うもの
export type DeriveParent = { id: string; title: string; durationMs: number };

// 誤りを示す場所。欄のほかに、派生の動画を選ぶリンク
export type CheckTarget = RequestField | "parent";

const parentMissingText = "派生を頼む動画を選んでください。";

// 送る前の検査。落ちた場所と文を、画面の上から順に返す
export function checkRequest(
  kind: RequestKind,
  values: RequestValues,
  parent: DeriveParent | undefined,
): Array<[CheckTarget, string]> {
  if (kind === "root") {
    return values.title.trim() === "" ? [["title", titleEmptyText]] : [];
  }
  const found: Array<[CheckTarget, string]> = [];
  if (parent === undefined) {
    found.push(["parent", parentMissingText]);
  }
  if (values.term.trim() === "") {
    found.push(["term", termEmptyText]);
  }
  const timeError = cutTimeError(values.time, parent?.durationMs ?? Number.POSITIVE_INFINITY);
  if (timeError !== null) {
    found.push(["time", timeError]);
  }
  return found;
}

export type RequestErrors = Partial<Record<CheckTarget, string>> & { banner?: RequestBanner };

// 欄の下と帯に出す文。送る前の検査に落ちたものを、PC の答えより先に出す
export function requestErrors(checked: Array<[CheckTarget, string]>, failure: unknown): RequestErrors {
  const { field, fieldText, banner } = splitRequestError(failure);
  const errors: RequestErrors = { banner };
  if (field !== undefined) {
    errors[field] = fieldText;
  }
  for (const [target, text] of checked) {
    errors[target] = text;
  }
  return errors;
}

export type RequestBody = Omit<CreateRequestRequest, "clientRequestId">;

type BodyInput = {
  kind: RequestKind;
  values: RequestValues;
  projectId: string;
  parent: DeriveParent | undefined;
  templateId: string;
  agent: AgentChoice;
};

// 送る中身。元の動画は題と解説する内容、派生は動画と用語と時刻だけを入れ、ほかは空にする（指示での手直しの項目は手直しの画面だけが使う）
export function requestBody({ kind, values, projectId, parent, templateId, agent }: BodyInput): RequestBody {
  const root = kind === "root";
  return {
    kind,
    projectId,
    templateId,
    title: root ? values.title : "",
    description: root ? values.description : "",
    parentVideoId: root ? "" : (parent?.id ?? ""),
    cutTimeMs: root ? 0 : (parseCutInput(values.time) ?? 0),
    term: root ? "" : values.term,
    videoId: "",
    instruction: "",
    agent: agent === "" ? null : agent,
  };
}
