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
  // 削除できたとき・もう無かったときに呼ぶ。閉じて、選び直しとフォーカスの行き先を決めるのは使う側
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
// 消せたときと同じく閉じて選び直し、決まりの文で知らせる。ほかの失敗は閉じずに Banner で出し、もう一度押せるようにする
export function TemplateDeleteDialog({ template, name: currentName, onClose, onDeleted }: TemplateDeleteDialogProps) {
  const mutation = useDeleteTemplateMutation();
  const name = displayName(currentName);
  const blocked = errorCode(mutation.error) === "TEMPLATE_IS_DEFAULT";
  const bodyRef = useRef<HTMLDivElement>(null);

  // 断られると、押した「削除する」が無くなってフォーカスが外れるので、確かめの中の「やめる」（最初のボタン）へ移す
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
    if (mutation.error === null || blocked || errorCode(mutation.error) === "TEMPLATE_NOT_FOUND") {
      return null;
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
          onError: (error) => {
            // もう無いので、押し直しても同じ答えにしかならない。消せたときと同じ行き先へ移る
            if (errorCode(error) === "TEMPLATE_NOT_FOUND") {
              showToast({ message: codeMessage("TEMPLATE_NOT_FOUND").title });
              onDeleted();
            }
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

  // 同じ位置の同じ部品なので、断られて実行のボタンを外しても dialog は開いたまま作り直されない
  return blocked ? (
    <Dialog open title={title} pending={mutation.isPending} onCancel={onClose}>
      {content}
    </Dialog>
  ) : (
    <Dialog open title={title} pending={mutation.isPending} onCancel={onClose} {...confirm}>
      {content}
    </Dialog>
  );
}
