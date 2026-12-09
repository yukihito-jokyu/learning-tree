import { Button } from "@learning-tree/ui/components/button";

type PublishPassphraseProps = {
  passphrase: string;
  onCopy: () => void;
  onDismiss: () => void;
};

// 作った合言葉を1度だけ示す区画（ui.md の「合言葉（自動で作り、作ったときに1度だけ示してコピーできる）」）。
// PC も保存しないので、閉じるともう出せない（作り直すだけができる）
export function PublishPassphrase({ passphrase, onCopy, onDismiss }: PublishPassphraseProps) {
  return (
    <section aria-label="作った合言葉" className="flex flex-col gap-2 rounded-lg bg-warning-soft p-4">
      <span className="text-caption font-bold">合言葉</span>
      <span className="text-heading tracking-widest">{passphrase}</span>
      <span className="text-caption text-muted-foreground">
        この合言葉はここで1度だけ示します。閉じる前にコピーして、見る人に伝えてください。
      </span>
      <div className="flex gap-2">
        <Button variant="outline" onClick={onCopy}>
          コピーする
        </Button>
        <Button variant="outline" onClick={onDismiss}>
          閉じる
        </Button>
      </div>
    </section>
  );
}
