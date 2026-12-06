import { useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { PlaceholderPanel } from "./placeholder-panel";
import { TemplateContentFields } from "./template-content-fields";
import type { TemplateKind } from "./template-fields";
import { TemplateKindField } from "./template-kind-field";
import { useTemplateForm } from "./use-template-form";
import { useTemplateSave } from "./use-template-save";

const emptyContent = { name: "", description: "", lengthLabel: "", body: "" };

// テンプレートを作る画面。「保存する」は検査して保存済みにし、テンプレートの画面へ戻ってそれを選ぶ。
// 「下書きを保存する」は検査なしで保存しこの画面に残る
export function TemplateCreateScreen() {
  const [kind, setKind] = useState<TemplateKind>("root");
  const [content, setContent] = useState(emptyContent);
  const { save, created, errors, clearError, pending } = useTemplateSave();
  const form = useTemplateForm({ kind, content, onChange: setContent, errors, clearError, autoFocus: true });
  const navigate = useNavigate();

  const run = async (asDraft: boolean) => {
    // 名前が無いまま空の下書きを作らないよう、また文字数の誤りで名前の無い下書きが残らないよう、送る前に確かめる
    if (!form.check()) {
      return;
    }
    const res = await save({ kind, ...content }, asDraft);
    if (res?.state === "saved") {
      void navigate({ to: "/templates", search: { templateId: res.templateId } });
    }
  };

  return (
    <div className="flex max-w-300 flex-col gap-6 p-8">
      <h1 className="text-title">テンプレートを作る</h1>
      {errors.banner === null ? null : (
        <Banner kind="destructive" title={errors.banner.title} description={errors.banner.description} />
      )}
      <div className="flex flex-wrap items-start gap-6">
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            void run(false);
          }}
          className="flex min-w-0 grow-999 basis-115 flex-col gap-5 rounded-lg border border-border bg-card p-6"
        >
          <TemplateKindField value={kind} locked={created} onChange={setKind} />
          <TemplateContentFields form={form} />
          <div className="flex flex-wrap gap-3 border-t border-border pt-4">
            <Link to="/templates" className={buttonVariants({ variant: "outline" })}>
              やめる
            </Link>
            <span className="flex-1" />
            <Button
              variant="outline"
              disabled={pending}
              onClick={() => {
                void run(true);
              }}
            >
              下書きを保存する
            </Button>
            <Button type="submit" pending={pending}>
              保存する
            </Button>
          </div>
        </form>
        <PlaceholderPanel
          kind={kind}
          lengthLabel={content.lengthLabel}
          used={form.placeholderCheck.used}
          onInsert={form.insert}
        />
      </div>
    </div>
  );
}
