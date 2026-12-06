import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { templateKinds } from "../../template-fields";
import { TemplateContentFields } from "./template-content-fields";
import { TemplateKindField } from "./template-kind-field";
import { TemplateNotFound } from "./template-not-found";
import type { TemplateEditSave } from "./use-template-edit-save";
import { useTemplateForm } from "./use-template-form";

type TemplateEditFormProps = {
  // 欄の初めの値と、保存で送る版
  template: TemplateResponse;
  editor: TemplateEditSave;
};

// テンプレートを直す欄とボタン。「保存する」は検査して保存済みにし一覧へ戻る。「下書きを保存する」は下書きのときだけ出し、
// 検査なしで保存してこの画面に残る。保存済みは下書きに戻せない（設計書の op=save_draft は draft だけ）。
// 「複製する」は保存してある中身を写した下書きを作り、その写しを直す画面へ移る
export function TemplateEditForm({ template, editor }: TemplateEditFormProps) {
  const { save, duplicate, errors, clearError, pending, duplicating } = editor;
  const form = useTemplateForm(
    {
      name: template.name,
      description: template.description,
      lengthLabel: template.lengthLabel,
      body: template.body,
    },
    errors,
    clearError,
  );
  const navigate = useNavigate();
  const isDraft = template.state === "draft";
  // 中核は種類を root か derive で返す。ほかの値は直せないので、見つからないときと同じに扱う
  const kind = templateKinds.find((k) => k.value === template.kind)?.value;

  const run = async (asDraft: boolean) => {
    if (!form.check()) {
      return;
    }
    const state = await save(
      { templateId: template.id, ...form.content, expectedRevision: template.revision },
      asDraft,
    );
    if (state === "saved") {
      void navigate({ to: "/templates" });
    }
  };

  if (kind === undefined) {
    return <TemplateNotFound />;
  }

  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        void run(false);
      }}
      className="flex flex-col gap-6"
    >
      {/* REVISION_CONFLICT は読み直して欄を作り直した後も出し続ける（誤りは画面の側で持つ） */}
      {errors.banner === null ? null : (
        <Banner kind="destructive" title={errors.banner.title} description={errors.banner.description} />
      )}
      <TemplateKindField value={kind} locked />
      <TemplateContentFields kind={kind} form={form} />
      <div className="flex gap-3">
        <Button type="submit" pending={pending} disabled={duplicating}>
          保存する
        </Button>
        {isDraft ? (
          <Button
            variant="outline"
            disabled={pending}
            onClick={() => {
              void run(true);
            }}
          >
            下書きを保存する
          </Button>
        ) : null}
        <Link to="/templates" className={buttonVariants({ variant: "outline" })}>
          やめる
        </Link>
        <Button
          variant="outline"
          className="ml-auto"
          pending={duplicating}
          disabled={pending}
          onClick={() => {
            void duplicate(template.id);
          }}
        >
          複製する
        </Button>
      </div>
    </form>
  );
}
