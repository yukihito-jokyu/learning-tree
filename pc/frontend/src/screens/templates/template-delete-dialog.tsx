import { useEffect, useRef } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { codeMessage, errorCode, errorMessage, errorProjectNames } from "../../error-messages";
import { useDeleteTemplateMutation } from "../../queries/template";

type TemplateDeleteDialogProps = {
  template: TemplateResponse;
  // 「やめる」と Esc で呼ぶ
  onClose: () => void;
  // 削除できたときに呼ぶ。閉じて、選び直しとフォーカスの行き先を決めるのは使う側
  onDeleted: () => void;
};

// 名前が空の下書きは、一覧の行（template-list）と同じく「（名前なし）」と呼ぶ
function displayName(template: TemplateResponse): string {
  return template.name.trim() === "" ? "（名前なし）" : template.name;
}

// 削除の確かめ（デザインの Templates.dc.html の「削除の確認」）。作った動画は消えないことと、元に戻せないことを示す。
// 下書きはもともと作るときの選択肢に出ないので、選択肢から消えることは示さない。
// どれかのプロジェクトの既定で断られたら（TEMPLATE_IS_DEFAULT）、本文を ui.md の文と既定にしているプロジェクトに替え、
// 「削除する」を押せなくする。ほかの失敗は閉じずに Banner で出し、もう一度押せるようにする
export function TemplateDeleteDialog({ template, onClose, onDeleted }: TemplateDeleteDialogProps) {
  const mutation = useDeleteTemplateMutation();
  const name = displayName(template);
  const blocked = errorCode(mutation.error) === "TEMPLATE_IS_DEFAULT";
  const bodyRef = useRef<HTMLDivElement>(null);

  // 断られると、押した「削除する」が押せなくなってフォーカスが外れるので、確かめの中の「やめる」（最初のボタン）へ移す
  useEffect(() => {
    if (blocked) {
      bodyRef.current?.closest("dialog")?.querySelector("button")?.focus();
    }
  }, [blocked]);

  const body = () => {
    if (blocked) {
      const text = codeMessage("TEMPLATE_IS_DEFAULT");
      const projectNames = errorProjectNames(mutation.error);
      return (
        <>
          <p>
            {text.title}
            {text.description}
          </p>
          {projectNames.length === 0 ? null : (
            <p>既定にしているプロジェクト：{projectNames.map((projectName) => `「${projectName}」`).join("")}</p>
          )}
        </>
      );
    }
    return template.state === "draft" ? (
      <p>これまでに作った動画は消えません。元に戻せません。</p>
    ) : (
      <p>これまでに作った動画は消えません。このテンプレートは、作るときの選択肢から消えます。元に戻せません。</p>
    );
  };

  // 削除の SAVE_FAILED は「保存できませんでした」ではなく、削除できなかったことを示す
  const failure = () => {
    if (mutation.error === null || blocked) {
      return null;
    }
    const text =
      errorCode(mutation.error) === "SAVE_FAILED"
        ? { title: "削除できませんでした。", description: "もう一度お試しください。" }
        : errorMessage(mutation.error);
    return <Banner kind="destructive" {...text} />;
  };

  return (
    <Dialog
      open
      title={`「${name}」を削除しますか`}
      confirmLabel="削除する"
      confirmVariant="destructive"
      pending={mutation.isPending}
      confirmDisabled={blocked}
      onConfirm={() => {
        mutation.mutate(
          { templateId: template.id },
          {
            onSuccess: () => {
              showToast({ message: `「${name}」を削除しました` });
              onDeleted();
            },
          },
        );
      }}
      onCancel={onClose}
    >
      <div ref={bodyRef} className="flex flex-col gap-3">
        {failure()}
        {body()}
      </div>
    </Dialog>
  );
}
