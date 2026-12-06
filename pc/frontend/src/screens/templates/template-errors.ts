import { errorCode, errorMessage, errorNames } from "../../error-messages";
import { templateFields } from "./template-fields";
import type { TemplateField } from "./template-fields";

// 誤りの文を、入力欄の下に出すもの（名前・説明・長さ・指示文）と Banner に出すものに分ける
const fieldByCode: Record<string, "name" | "description" | "lengthLabel" | "body"> = {
  TEMPLATE_INVALID_NAME: "name",
  TEMPLATE_INVALID_DESCRIPTION: "description",
  TEMPLATE_INVALID_LENGTH_LABEL: "lengthLabel",
  TEMPLATE_INVALID_BODY: "body",
  MISSING_PLACEHOLDER: "body",
  UNKNOWN_PLACEHOLDER: "body",
};

export type TemplateErrors = {
  name?: string;
  description?: string;
  lengthLabel?: string;
  body?: string;
  banner: { title: string; description: string } | null;
};

// 誤りを出す欄。誤りが欄のものでなければ undefined
export function errorField(errors: TemplateErrors): TemplateField | undefined {
  return templateFields.find((field) => errors[field] !== undefined);
}

export function splitTemplateError(error: unknown): TemplateErrors {
  if (error === null) {
    return { banner: null };
  }
  const text = errorMessage(error);
  const code = errorCode(error);
  const field = code === undefined ? undefined : fieldByCode[code];
  if (field === undefined) {
    return { banner: text };
  }
  // 差し込む項目の誤りは、足りない名前か差し込めない名前を {名前} の形で添える
  const names = errorNames(error).map((name) => `{${name}}`);
  const namesText = names.length === 0 ? "" : `${names.join("・")}。`;
  return { [field]: `${text.title}${namesText}${text.description}`, banner: null };
}
