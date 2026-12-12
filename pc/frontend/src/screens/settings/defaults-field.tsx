import type { AppSettingResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { MicIcon } from "@learning-tree/ui/icons/mic";
import { DefaultExportField } from "./default-export-field";
import { SettingSwitchField } from "./setting-switch-field";
import { SettingsPanel } from "./settings-panel";

type DefaultsFieldProps = {
  settings: readonly AppSettingResponse[];
};

// 設定の既定の値の区画（デザインの Settings.dc.html の「動画」の区画）。「声を作る・選ぶ」で設定 › 声の画面を開き、
// その下に既定の書き出しと、派生の最初に「どこから来たか」の場面を入れるかを置く（デザインの並び）
export function DefaultsField({ settings }: DefaultsFieldProps) {
  return (
    <SettingsPanel headingId="defaults-heading" title="既定の値">
      <Link to="/settings/voice" className={`${buttonVariants({ variant: "outline" })} self-start`}>
        <MicIcon className="size-5" />
        声を作る・選ぶ
      </Link>
      <DefaultExportField settings={settings} />
      <SettingSwitchField
        settings={settings}
        settingKey="add_origin_scene"
        label="派生の最初に「どこから来たか」の場面を入れる"
        description="元の動画の題と時刻を、派生の冒頭に出します。"
        onText="派生の最初に「どこから来たか」の場面を入れるようにしました"
        offText="派生の最初に「どこから来たか」の場面を入れないようにしました"
      />
    </SettingsPanel>
  );
}
