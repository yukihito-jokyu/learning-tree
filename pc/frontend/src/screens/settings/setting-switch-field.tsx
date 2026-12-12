import type { AppSettingResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { Banner } from "@learning-tree/ui/components/banner";
import { Switch } from "@learning-tree/ui/components/switch";
import { useAppSettingChoice } from "./use-app-setting-choice";

type SettingSwitchFieldProps = {
  // 保存してある設定の一覧。この設定が "0" のときだけオフにする（保存していなければオン）
  settings: readonly AppSettingResponse[];
  // 設定の名前（app_settings の key）。値は 0 か 1
  settingKey: string;
  label: string;
  description: string;
  // 保存できたときの知らせの文
  onText: string;
  offText: string;
};

// 0 か 1 の設定（キューを自動で進める・「どこから来たか」の場面）のスイッチ。デザインの Settings.dc.html の st-switch どおり、
// 名前と説明を左に、スイッチを右に置く。切り替えたらそのまま保存する
export function SettingSwitchField({
  settings,
  settingKey,
  label,
  description,
  onText,
  offText,
}: SettingSwitchFieldProps) {
  const value = settings.find((setting) => setting.key === settingKey)?.value;
  const { selected, save, bannerText } = useAppSettingChoice({
    settingKey,
    saved: value === "0" ? "0" : "1",
    savedText: (next) => (next === "1" ? onText : offText),
  });

  return (
    <>
      <Switch
        label={label}
        description={description}
        checked={selected === "1"}
        onCheckedChange={(checked) => {
          save(checked ? "1" : "0");
        }}
      />
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
    </>
  );
}
