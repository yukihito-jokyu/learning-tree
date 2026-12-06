import { useEffect, useRef, useState } from "react";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { TemplateDeleteDialog } from "./template-delete-dialog";

// テンプレートの削除の確かめと、消した後のフォーカス。確かめは、消したテンプレートの欄が無くなっても最後まで出せるよう、
// 欄の外（3つの区画の枠）に置く。開く前の「削除する」は欄ごと作り直されて無くなるので、確かめが閉じて一覧から消えた後に、
// 枠（rootRef）の中の選んだ行へ、無ければ種類の切り替えへフォーカスを移す。onDeleted で、使う側が別のテンプレートを選び直す
export function useTemplateDelete(
  templates: readonly TemplateResponse[],
  onDeleted: (template: TemplateResponse) => void,
) {
  // 削除の確かめを開いているテンプレート（開いたときの内容）と、開いたときの名前（保存していない変更があれば直している名前）
  const [deleting, setDeleting] = useState<{ template: TemplateResponse; name: string } | null>(null);
  // 削除できて、一覧から消えるのを待っているテンプレートの ID
  const deletedId = useRef<string | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);

  // 確かめが開いている間は、ほかの場所にフォーカスを移せないので待つ
  useEffect(() => {
    const id = deletedId.current;
    if (id === null || deleting !== null || templates.some((t) => t.id === id)) {
      return;
    }
    deletedId.current = null;
    const root = rootRef.current;
    const target =
      root?.querySelector<HTMLElement>('[aria-label="テンプレートの一覧"] [aria-current="true"]') ??
      root?.querySelector<HTMLElement>('input[name="template-kind"]:checked');
    target?.focus();
  }, [templates, deleting]);

  const deleteDialog =
    deleting === null ? null : (
      <TemplateDeleteDialog
        // 欄（TemplateEditor）と同じ親に並ぶので、欄のキー（テンプレートの ID）と重ならないキーにする
        key={`delete-${deleting.template.id}`}
        template={deleting.template}
        name={deleting.name}
        onClose={() => {
          setDeleting(null);
        }}
        onDeleted={() => {
          deletedId.current = deleting.template.id;
          setDeleting(null);
          onDeleted(deleting.template);
        }}
      />
    );

  return {
    rootRef,
    openDelete: (template: TemplateResponse, name: string) => {
      setDeleting({ template, name });
    },
    deleteDialog,
  };
}
