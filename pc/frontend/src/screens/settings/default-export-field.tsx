import type { AppSettingResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { Banner } from "@learning-tree/ui/components/banner";
import { Radio } from "@learning-tree/ui/components/radio";
import { defaultExportKey, defaultExportOptions, toDefaultExport } from "../../default-export";
import { useAppSettingChoice } from "./use-app-setting-choice";

type DefaultExportFieldProps = {
  // 保存してある設定の一覧。既定の書き出しを保存していなければ MP4 だけにする
  settings: readonly AppSettingResponse[];
};

// 設定の既定の値の区画の、既定の書き出し。デザインは MP4 と PowerPoint の2つのチェックボックスだが、ui.md と data.md の
// 値は「MP4だけ・MP4とPowerPoint」の2つなので、その2つから選ぶ Radio にする。選んだらそのまま保存する
export function DefaultExportField({ settings }: DefaultExportFieldProps) {
  const { selected, save, bannerText } = useAppSettingChoice({
    settingKey: defaultExportKey,
    saved: toDefaultExport(settings.find((setting) => setting.key === defaultExportKey)?.value),
    savedText: (value) =>
      `既定の書き出しを「${defaultExportOptions.find((option) => option.value === value)?.label ?? value}」にしました`,
  });

  return (
    <>
      <Radio
        legend="既定の書き出し"
        name="default-export"
        options={defaultExportOptions}
        value={selected}
        onValueChange={save}
      />
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
    </>
  );
}
