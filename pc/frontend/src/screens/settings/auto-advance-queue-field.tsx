import type { AppSettingResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { Banner } from "@learning-tree/ui/components/banner";
import { Switch } from "@learning-tree/ui/components/switch";
import { useAppSettingChoice } from "./use-app-setting-choice";

// キューを自動で進めるの設定の名前（app_settings の key）。値は 0 か 1 で、保存していなければ 1（進める）
const autoAdvanceQueueKey = "auto_advance_queue";

type AutoAdvanceQueueFieldProps = {
  // 保存してある設定の一覧。この設定が "0" のときだけ進めない
  settings: readonly AppSettingResponse[];
};

// 設定の作成の AI の区画の、キューを自動で進める（ui.md の設定）。デザインの Settings.dc.html どおり、作業フォルダの下に
// 名前と説明を左に、スイッチを右に置く。切り替えたらそのまま保存する
export function AutoAdvanceQueueField({ settings }: AutoAdvanceQueueFieldProps) {
  const value = settings.find((setting) => setting.key === autoAdvanceQueueKey)?.value;
  const { selected, save, bannerText } = useAppSettingChoice({
    settingKey: autoAdvanceQueueKey,
    saved: value === "0" ? "0" : "1",
    savedText: (next) => (next === "1" ? "キューを自動で進めるようにしました" : "キューを自動で進めないようにしました"),
  });

  return (
    <>
      <Switch
        label="キューを自動で進める"
        description="1本できたら、次の依頼をすぐに始めます。"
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
