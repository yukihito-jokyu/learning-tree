import { Badge } from "@learning-tree/ui/components/badge";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";

// 「PC」の区画の、つないだ後の表示。デザインの「自宅のPC」「Claude Code 接続中」の行と「このスマホを外す」は、
// PC の名前と接続の状態をスマホがまだ知らず、外す操作も別の issue なので出さない。人が決めた（2026-12-09、PR #254 の質問で答えた）
export function DevicePairedNote() {
  return (
    <div className="flex flex-col items-start gap-2">
      <Badge kind="success">
        <CircleCheckIcon />
        つながっています
      </Badge>
      <p className="text-body">このスマホはPCとつながっています。</p>
    </div>
  );
}
