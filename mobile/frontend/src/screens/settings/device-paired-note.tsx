import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";

type DevicePairedNoteProps = {
  // 「このスマホを外す」を押した（確かめの窓を開く）
  onUnpair: () => void;
};

// 「PC」の区画の、つないだ後の表示。デザインの「自宅のPC」「Claude Code 接続中」の行は、PC の名前と接続の状態をスマホが
// まだ知らないので出さない。人が決めた（2026-12-09、PR #254 の質問で答えた）。
// 「このスマホを外す」はデザインのとおり、区画の幅いっぱいの控えめのボタンを取り消しの色の文で置く（#261）
export function DevicePairedNote({ onUnpair }: DevicePairedNoteProps) {
  return (
    <div className="flex flex-col items-start gap-3">
      <Badge kind="success">
        <CircleCheckIcon />
        つながっています
      </Badge>
      <p className="text-body">このスマホはPCとつながっています。</p>
      <Button type="button" variant="outline" className="w-full text-destructive" onClick={onUnpair}>
        このスマホを外す
      </Button>
    </div>
  );
}
