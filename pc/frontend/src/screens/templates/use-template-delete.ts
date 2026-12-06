import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { codeMessage, errorCode, errorMessage, errorProjectNames } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import type { TemplateKind } from "./template-fields";
import { useDeleteTemplateMutation } from "../../queries/template";

// 名前が空の下書きは、一覧の行（template-list）と同じく「（名前なし）」と呼ぶ
function displayName(name: string): string {
  return name.trim() === "" ? "（名前なし）" : name;
}

// 断られた・失敗したときに確かめの上に出す Banner の文。既定で断られたときは本文を替えるので出さない
function failureBanner(error: unknown): ErrorText | null {
  const code = errorCode(error);
  if (error === null || code === "TEMPLATE_IS_DEFAULT") {
    return null;
  }
  if (code === "TEMPLATE_NOT_FOUND") {
    return { title: "このテンプレートはもうありません。", description: "閉じると、一覧から選び直します。" };
  }
  // 削除の SAVE_FAILED は「保存できませんでした」ではなく、削除できなかったことを示す
  return code === "SAVE_FAILED"
    ? { title: "削除できませんでした。", description: "もう一度お試しください。" }
    : errorMessage(error);
}

type TemplateDeleteOptions = {
  // テンプレートの一覧。消した後に選ばれる行（画面に出している種類の一覧の最初の1つ）を決める
  templates: readonly TemplateResponse[];
  // 画面に出している種類（pickTemplate の答え）。使う側はこの種類で選び直すので、フォーカスの行き先もこの種類から探す。
  // もう無かったときは、一覧の読み直しで種類が替わっていることがある（派生用を開いていても、住所の ID が無くなり元の動画用に戻る）
  kind: TemplateKind;
  // 消せたときと、もう無かったと分かった後に閉じたときに、消したテンプレートで呼ぶ。使う側が保存していない変更を捨て、
  // 画面に出している種類の一覧の最初の1つを選び直す
  onDeleted: (template: TemplateResponse) => void;
};

// テンプレートの削除の確かめ（デザインの「削除の確認」）の判断。確かめは、消したテンプレートの欄が無くなっても最後まで出せるよう、
// 欄の外（3つの区画の枠）に置く。どれかのプロジェクトの既定で断られたら（TEMPLATE_IS_DEFAULT）、本文を ui.md の文と
// 既定にしているプロジェクトに替えて「やめる」だけにする。開いている間に無くなっていたら（TEMPLATE_NOT_FOUND）、押し直しても
// 同じ答えにしかならないので、閉じずに Banner で示して「やめる」だけにし、閉じたら消せたときと同じ所へ選び直す。
// ほかの失敗は閉じずに Banner で出し、もう一度押せるようにする。消した後は、押した「削除する」が欄ごと無くなるので、
// 枠（rootRef）の中の次に選ばれる行へ、無ければ種類の切り替えへフォーカスを移す
export function useTemplateDelete({ templates, kind, onDeleted }: TemplateDeleteOptions) {
  // 削除の確かめを開いているテンプレート（開いたときの内容）と、開いたときの名前（保存していない変更があれば直している名前）
  const [target, setTarget] = useState<{ template: TemplateResponse; name: string } | null>(null);
  const [error, setError] = useState<unknown>(null);
  const mutation = useDeleteTemplateMutation();
  const rootRef = useRef<HTMLDivElement>(null);
  // 確かめの本文。断られた後に、確かめの中の「やめる」を探す
  const bodyRef = useRef<HTMLDivElement>(null);
  const code = errorCode(error);
  const blocked = code === "TEMPLATE_IS_DEFAULT";
  const gone = code === "TEMPLATE_NOT_FOUND";

  const close = () => {
    setTarget(null);
    setError(null);
  };

  // 確かめを閉じてから、次に選ばれる行へ移る。dialog は閉じるときに開く前の場所（消える欄の「削除する」）へフォーカスを戻すので、
  // 閉じたのを描いてから移す。次に選ばれる行は、選び直す前からある同じ行なので、選び直した後もフォーカスは残る
  const finish = (template: TemplateResponse) => {
    flushSync(close);
    const next = templates.find((t) => t.kind === kind && t.id !== template.id);
    const root = rootRef.current;
    const focusTarget =
      next === undefined
        ? root?.querySelector<HTMLElement>('input[name="template-kind"]:checked')
        : root?.querySelector<HTMLElement>(`[data-template-id="${next.id}"]`);
    focusTarget?.focus();
    onDeleted(template);
  };

  const confirm = async (deleting: { template: TemplateResponse; name: string }) => {
    setError(null);
    try {
      await mutation.mutateAsync({ templateId: deleting.template.id });
    } catch (error_) {
      // 実行できないと分かると、押した「削除する」が無くなってフォーカスが外れるので、描いてから確かめの中の「やめる」（最初のボタン）へ移す
      flushSync(() => {
        setError(error_);
      });
      const failed = errorCode(error_);
      if (failed === "TEMPLATE_IS_DEFAULT" || failed === "TEMPLATE_NOT_FOUND") {
        bodyRef.current?.closest("dialog")?.querySelector("button")?.focus();
      }
      return;
    }
    showToast({ message: `「${displayName(deleting.name)}」を削除しました` });
    finish(deleting.template);
  };

  return {
    rootRef,
    openDelete: (template: TemplateResponse, name: string) => {
      mutation.reset();
      setError(null);
      setTarget({ template, name });
    },
    // 開いている確かめ。閉じていれば null
    deleting:
      target === null
        ? null
        : {
            template: target.template,
            name: displayName(target.name),
            bodyRef,
            // 既定で断られたときの本文（ui.md の文と、既定にしているプロジェクトの名前）
            blockedBy: blocked
              ? { text: codeMessage("TEMPLATE_IS_DEFAULT"), projectNames: errorProjectNames(error) }
              : null,
            gone,
            banner: failureBanner(error),
            // 実行できないと分かった後は、実行のボタンを出さない
            cancelOnly: blocked || gone,
            pending: mutation.isPending,
            confirm: () => {
              void confirm(target);
            },
            // 「やめる」と Esc。もう無かったと分かった後は、消せたときと同じ所へ選び直す
            cancel: () => {
              if (gone) {
                finish(target.template);
              } else {
                close();
              }
            },
          },
  };
}

export type TemplateDeleting = NonNullable<ReturnType<typeof useTemplateDelete>["deleting"]>;
