import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";

type YouTubeWaitingDialogProps = {
  open: boolean;
  onCancel: () => void;
};

// ブラウザーで許可するのを待つ窓。元に戻せない操作の確かめではないので、alertdialog の Dialog ではなく
// role=dialog の FormDialog にする（デザインのスマホをつなぐの待つ窓と同じ）。開くと中の「やめる」へフォーカスが移り、Esc でもやめる
export function YouTubeWaitingDialog({ open, onCancel }: YouTubeWaitingDialogProps) {
  return (
    <FormDialog open={open} title="ブラウザーで許可してください" onClose={onCancel} className="max-w-110">
      <div className="flex flex-col gap-3">
        <ol className="flex list-decimal flex-col gap-1.5 pl-5 text-body text-muted-foreground">
          <li>開いたブラウザーで、Google のアカウントを選びます。</li>
          <li>動画を上げる許可と、動画を管理する許可を、どちらも許可します。</li>
        </ol>
        <p className="flex items-center gap-2 text-label">
          <LoaderCircleIcon className="size-4.5 motion-safe:animate-spin" />
          ブラウザーからの答えを待っています。
        </p>
        <div className="flex justify-end">
          <Button variant="outline" onClick={onCancel}>
            やめる
          </Button>
        </div>
      </div>
    </FormDialog>
  );
}
