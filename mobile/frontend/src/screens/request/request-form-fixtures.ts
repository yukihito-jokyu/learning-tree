import { renderHook } from "@testing-library/react";
import { queryWrapper } from "./request-fakes";
import { useRequestForm } from "./use-request-form";
import type { RequestFormOptions } from "./use-request-form";

// 頼む画面のフックのテストで使う、プロジェクト・テンプレート・派生の動画の見本と、フックを描く関数

const project = {
  id: "p1",
  name: "Go標準パッケージ",
  description: "",
  videoCount: 3,
  making: false,
  defaultRootTemplateId: "r2",
  defaultDeriveTemplateId: null,
};
const template = (id: string, kind: string, isDefault = false) => ({
  id,
  kind,
  name: id,
  description: "",
  lengthLabel: "",
  isDefault,
});
export const rootOptions: RequestFormOptions = {
  kind: "root",
  project,
  parent: undefined,
  templates: [template("r1", "root", true), template("r2", "root")],
};
export const deriveOptions: RequestFormOptions = {
  kind: "derive",
  project,
  parent: { id: "v1", title: "第3回 io", durationMs: 504_000 },
  templates: [template("d1", "derive"), template("d2", "derive", true)],
};

export function renderForm(options: RequestFormOptions) {
  return renderHook((props: RequestFormOptions) => useRequestForm(props), {
    wrapper: queryWrapper(),
    initialProps: options,
  });
}
