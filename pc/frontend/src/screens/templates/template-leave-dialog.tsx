import { useBlocker } from "@tanstack/react-router";
import { Dialog } from "@learning-tree/ui/components/dialog";

type TemplateLeaveDialogProps = {
  // 保存していない変更のある、テンプレートの ID と今の欄の名前
  editedNames: ReadonlyMap<string, string>;
};

// 保存していない変更があるまま、テンプレートの画面から別の画面へ移ろうとしたときの確かめ。
// テンプレートを選び直すのは同じ画面の中なので確かめない。アプリを閉じるときは対象にしない。
// 名前が空の変更は、一覧の行（template-list）と同じく「（名前なし）」と呼ぶ
export function TemplateLeaveDialog({ editedNames }: TemplateLeaveDialogProps) {
  const blocker = useBlocker({
    shouldBlockFn: ({ next }) => editedNames.size > 0 && next.routeId !== "/templates/",
    enableBeforeUnload: false,
    withResolver: true,
  });

  if (blocker.status !== "blocked") {
    return null;
  }
  return (
    <Dialog
      open
      title={`保存していない変更が${editedNames.size}件あります。捨てて移りますか？`}
      confirmLabel="捨てて移る"
      confirmVariant="destructive"
      cancelLabel="このまま残る"
      onConfirm={blocker.proceed}
      onCancel={blocker.reset}
    >
      <p>
        {[...editedNames.values()].map((name) => `「${name.trim() === "" ? "（名前なし）" : name}」`).join("")}
        の変更が消えます。
        <span className="font-bold">元に戻せません。</span>
      </p>
    </Dialog>
  );
}
