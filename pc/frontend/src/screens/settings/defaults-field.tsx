import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { MicIcon } from "@learning-tree/ui/icons/mic";
import { SettingsPanel } from "./settings-panel";

// 設定の既定の値の区画。今は「声を作る・選ぶ」で設定 › 声の画面を開くだけを出す（デザインの Settings.dc.html の「動画」の区画）。
// 既定の書き出しなどのほかの欄は、それぞれの issue で足す
export function DefaultsField() {
  return (
    <SettingsPanel headingId="defaults-heading" title="既定の値">
      <Link to="/settings/voice" className={`${buttonVariants({ variant: "outline" })} self-start`}>
        <MicIcon className="size-5" />
        声を作る・選ぶ
      </Link>
    </SettingsPanel>
  );
}
