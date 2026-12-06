import { useState } from "react";
import { useNavigate } from "@tanstack/react-router";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { TemplateCreateDialog } from "./template-create-dialog";
import type { TemplateKind } from "./template-fields";
import type { CreatedDraft } from "./use-template-create";

type TemplateCreateProps = {
  // 作るモーダルを出しているか
  open: boolean;
  // 開いたときに選んでおく種類。テンプレートの画面で今出している種類
  initialKind: TemplateKind;
  // テンプレートの一覧。覚えた下書きの今の名前と版を見る
  templates: readonly TemplateResponse[];
  // モーダルを閉じたとき（作り終えたときも）に呼ぶ
  onClose: () => void;
};

// テンプレートを作るモーダルと、そこで作って名前を入れられなかった下書き。下書きはモーダルを閉じても覚えておき、
// 開き直したときに op=create をやり直さず同じ行へ名前を入れる（名前の無い下書きを増やさない）
export function TemplateCreate({ open, initialKind, templates, onClose }: TemplateCreateProps) {
  const navigate = useNavigate({ from: "/templates/" });
  const [createdDraft, setCreatedDraft] = useState<CreatedDraft | null>(null);
  // 編集で名前を入れた下書きはもう使わない。版は一覧の新しい値を使う（一覧に無ければ覚えた版）
  const listed = createdDraft === null ? undefined : templates.find((t) => t.id === createdDraft.templateId);
  const draft =
    createdDraft === null || (listed !== undefined && listed.name !== "")
      ? null
      : { ...createdDraft, revision: listed?.revision ?? createdDraft.revision };

  const select = (templateId: string) => {
    void navigate({ search: { templateId } });
  };

  if (!open) {
    return null;
  }
  return (
    <TemplateCreateDialog
      initialKind={initialKind}
      draft={draft}
      onDraftCreated={setCreatedDraft}
      onCreated={(templateId) => {
        setCreatedDraft(null);
        onClose();
        select(templateId);
      }}
      onClose={() => {
        onClose();
        // 名前を入れられなかった下書きは、選んでから閉じる。名前は編集の欄で後から入れられる
        if (draft !== null) {
          select(draft.templateId);
        }
      }}
    />
  );
}
