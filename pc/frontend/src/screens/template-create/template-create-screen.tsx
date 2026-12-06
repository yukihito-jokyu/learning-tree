import { useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { showToast } from "@learning-tree/ui/components/toast";
import type { TemplateKind } from "../../template-fields";
import { TemplateContentFields } from "./template-content-fields";
import { TemplateKindField } from "./template-kind-field";
import { useTemplateForm } from "./use-template-form";
import { useTemplateSave } from "./use-template-save";

const emptyContent = { name: "", description: "", lengthLabel: "", body: "" };

// テンプレートを作る画面。「保存する」は検査して保存済みにし一覧へ戻る。「下書きを保存する」は検査なしで保存しこの画面に残る
export function TemplateCreateScreen() {
  const [kind, setKind] = useState<TemplateKind>("root");
  const { save, created, errors, clearError, pending } = useTemplateSave();
  const form = useTemplateForm(emptyContent, errors, clearError);
  const navigate = useNavigate();

  const run = async (asDraft: boolean) => {
    // 名前が無いまま空の下書きを作らないよう、また文字数の誤りで名前の無い下書きが残らないよう、送る前に確かめる
    if (!form.check()) {
      return;
    }
    const state = await save({ kind, ...form.content }, asDraft);
    if (state === "draft") {
      showToast({ message: "下書きを保存しました" });
    } else if (state === "saved") {
      showToast({ message: "保存しました" });
      void navigate({ to: "/templates" });
    }
  };

  return (
    <div className="flex max-w-3xl flex-col gap-6 p-8">
      <h1 className="text-title">テンプレートを作る</h1>
      {errors.banner === null ? null : (
        <Banner kind="destructive" title={errors.banner.title} description={errors.banner.description} />
      )}
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void run(false);
        }}
        className="flex flex-col gap-6"
      >
        <TemplateKindField value={kind} locked={created} onChange={setKind} />
        <TemplateContentFields kind={kind} form={form} />
        <div className="flex gap-3">
          <Button type="submit" pending={pending}>
            保存する
          </Button>
          <Button
            variant="outline"
            disabled={pending}
            onClick={() => {
              void run(true);
            }}
          >
            下書きを保存する
          </Button>
          <Link to="/templates" className={buttonVariants({ variant: "outline" })}>
            やめる
          </Link>
        </div>
      </form>
    </div>
  );
}
