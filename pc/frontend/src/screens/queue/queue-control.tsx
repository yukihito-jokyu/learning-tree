import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { PauseIcon } from "@learning-tree/ui/icons/pause";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import type { useQueueControl } from "./use-queue-control";

type QueueControlProps = {
  control: ReturnType<typeof useQueueControl>;
};

// 見出しの右の「キューを止める」「キューを再開する」（デザインの Queue.dc.html の控えめのボタン）。
// 押した後も同じボタンの文だけが替わるので、フォーカスはボタンに残る。判断は use-queue-control.ts
export function QueueControlButton({ control }: QueueControlProps) {
  if (!control.ready) {
    return null;
  }
  const icon = control.paused ? <PlayIcon className="size-5" /> : <PauseIcon className="size-5" />;
  return (
    <Button variant="outline" pending={control.pending} onClick={control.toggle}>
      {control.pending ? null : icon}
      {control.paused ? "キューを再開する" : "キューを止める"}
    </Button>
  );
}

// 見出しの下の帯。止められなかったときの誤りと、止めている間の注意（デザインの Queue.dc.html の注意の帯）
export function QueueControlBanners({ control }: QueueControlProps) {
  return (
    <>
      {control.error === null ? null : (
        <Banner kind="destructive" title={control.error.title} description={control.error.description} />
      )}
      {control.banner === null ? null : (
        <Banner kind="warning" title={control.banner.title} description={control.banner.description} />
      )}
    </>
  );
}
