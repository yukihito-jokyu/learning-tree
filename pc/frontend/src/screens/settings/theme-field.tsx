import { Banner } from "@learning-tree/ui/components/banner";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";
import type { Theme } from "../../theme";
import { themeKey, toTheme } from "../../theme";
import { SettingsPanel } from "./settings-panel";

const themeOptions: ReadonlyArray<{ value: Theme; label: string }> = [
  { value: "system", label: "端末に合わせる" },
  { value: "light", label: "明" },
  { value: "dark", label: "暗" },
];

type ThemeFieldProps = {
  // 保存してある明暗の設定
  theme: Theme;
};

// 設定の表示の区画。デザインどおり「明るさ」の横に SegmentedControl を置く。選んだら、そのまま保存する。保存できたら、根元が記録を読み直して全ての画面に当てる
export function ThemeField({ theme }: ThemeFieldProps) {
  const mutation = useUpdateAppSettingMutation();
  // 保存の間は選んだ値を出す。失敗したら記録の値に戻す
  const selected = mutation.isPending ? toTheme(mutation.variables.value) : theme;

  const save = (value: string) => {
    mutation.reset();
    mutation.mutate(
      { key: themeKey, value },
      {
        onSuccess: () => {
          // 文はデザインの前半に合わせる。後半の「開き直すと…」は付けない（保存の後に根元がすぐ全ての画面に当てるため）
          const label = themeOptions.find((option) => option.value === toTheme(value))?.label ?? value;
          showToast({ message: `表示を「${label}」にしました` });
        },
      },
    );
  };

  const bannerText = mutation.error === null ? null : errorMessage(mutation.error);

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
