import { Banner } from "@learning-tree/ui/components/banner";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import type { Theme } from "../../theme";
import { SettingsPanel } from "./settings-panel";
import { themeOptions, useThemeSetting } from "./use-theme-setting";

type ThemeFieldProps = {
  // 保存してある明暗の設定
  theme: Theme;
};

// 設定の表示の区画。デザインどおり「明るさ」の横に SegmentedControl を置く。判断は use-theme-setting.ts
export function ThemeField({ theme }: ThemeFieldProps) {
  const { selected, save, bannerText } = useThemeSetting(theme);

  return (
    <SettingsPanel headingId="theme-heading" title="表示">
      <div className="flex flex-wrap items-center gap-4">
        <span aria-hidden="true" className="flex-1 text-body">
          明るさ
        </span>
        <SegmentedControl
          legend="明るさ"
          name="theme"
          options={themeOptions}
          value={selected}
          onValueChange={save}
          className="w-85 max-w-full"
        />
      </div>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
    </SettingsPanel>
  );
}
