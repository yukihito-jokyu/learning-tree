import { useEffect, useRef } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { codeMessage, errorCode, errorMessage, errorProjectNames } from "../../error-messages";
import { useDeleteTemplateMutation } from "../../queries/template";

type TemplateDeleteDialogProps = {
  template: TemplateResponse;
  // 開いたときの名前。保存していない変更があれば直している名前（一覧の行と同じ）
  name: string;
  // 「やめる」と Esc で呼ぶ
  onClose: () => void;
  // 削除できたときと、もう無かったと分かった後に「やめる」と Esc で閉じたときに呼ぶ。閉じて、選び直しとフォーカスの行き先を決めるのは使う側
  onDeleted: () => void;
};

// 名前が空の下書きは、一覧の行（template-list）と同じく「（名前なし）」と呼ぶ
function displayName(name: string): string {
  return name.trim() === "" ? "（名前なし）" : name;
}

// 削除の確かめ（デザインの Templates.dc.html の「削除の確認」）。作った動画は消えないことと、元に戻せないことを示す。
// 下書きはもともと作るときの選択肢に出ないので、選択肢から消えることは示さない。
// どれかのプロジェクトの既定で断られたら（TEMPLATE_IS_DEFAULT）、本文を ui.md の文と既定にしているプロジェクトに替え、
// デザインのとおり「削除する」を出さずに「やめる」だけにする。開いている間に無くなっていたら（TEMPLATE_NOT_FOUND）、
// 押し直しても同じ答えにしかならないので、閉じずに ui.md の文を Banner で出して「やめる」だけにし、閉じたら消せたときと
// 同じ所へ選び直す（失敗は Toast で済ませない）。ほかの失敗は閉じずに Banner で出し、もう一度押せるようにする
export function TemplateDeleteDialog({ template, name: currentName, onClose, onDeleted }: TemplateDeleteDialogProps) {
  const mutation = useDeleteTemplateMutation();
  const name = displayName(currentName);
  const blocked = errorCode(mutation.error) === "TEMPLATE_IS_DEFAULT";
  const gone = errorCode(mutation.error) === "TEMPLATE_NOT_FOUND";
  // 実行できないと分かった後は、実行のボタンを出さない
  const cancelOnly = blocked || gone;
  const bodyRef = useRef<HTMLDivElement>(null);

  // 実行できないと分かると、押した「削除する」が無くなってフォーカスが外れるので、確かめの中の「やめる」（最初のボタン）へ移す
  useEffect(() => {
    if (cancelOnly) {
      bodyRef.current?.closest("dialog")?.querySelector("button")?.focus();
    }
  }, [cancelOnly]);

  const body = () => {
    if (gone) {
      return null;
    }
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
    if (gone) {
      return (
        <Banner
          kind="destructive"
          title="このテンプレートはもうありません。"
          description="閉じると、一覧から選び直します。"
        />
      );
    }
    const text =
      errorCode(mutation.error) === "SAVE_FAILED"
        ? { title: "削除できませんでした。", description: "もう一度お試しください。" }
        : errorMessage(mutation.error);
    return <Banner kind="destructive" {...text} />;
  };

  const confirm = {
    confirmLabel: "削除する",
    confirmVariant: "destructive",
    onConfirm: () => {
      mutation.mutate(
        { templateId: template.id },
        {
          onSuccess: () => {
            showToast({ message: `「${name}」を削除しました` });
            onDeleted();
          },
        },
      );
    },
  } as const;

  const content = (
    <div ref={bodyRef} className="flex flex-col gap-3">
      {failure()}
      {body()}
    </div>
  );
  const title = `「${name}」を削除しますか`;

  // 同じ位置の同じ部品なので、実行のボタンを外しても dialog は開いたまま作り直されない。
  // もう無かったときは、閉じたら消せたときと同じ所へ選び直す（一覧は削除の答えで読み直している）
  return cancelOnly ? (
    <Dialog open title={title} pending={mutation.isPending} onCancel={gone ? onDeleted : onClose}>
      {content}
    </Dialog>
  ) : (
    <Dialog open title={title} pending={mutation.isPending} onCancel={onClose} {...confirm}>
      {content}
    </Dialog>
  );
}
