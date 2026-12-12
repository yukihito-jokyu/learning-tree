import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";

type DevicePairedNoteProps = {
  // 「このスマホを外す」を押した（確かめの窓を開く）
  onUnpair: () => void;
};

// 「PC」の区画の、つないだ後の表示。デザインの「自宅のPC」「Claude Code 接続中」の行と「このスマホを外す」は、
// PC の名前と接続の状態をスマホがまだ知らず、外す操作も別の issue なので出さない。人が決めた（2026-12-09、PR #254 の質問で答えた）
// #261 で、上の「別の issue」の「このスマホを外す」を出す。デザインのとおり、区画の幅いっぱいの控えめのボタンを取り消しの色の文で
// 置く（作業役の案（人の確認待ち、#261））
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
