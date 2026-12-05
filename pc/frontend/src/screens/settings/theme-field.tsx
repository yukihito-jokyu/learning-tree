import { Banner } from "@learning-tree/ui/components/banner";
import { Radio } from "@learning-tree/ui/components/radio";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";
import type { Theme } from "../../theme";
import { themeKey, toTheme } from "../../theme";

const themeOptions: ReadonlyArray<{ value: Theme; label: string }> = [
  { value: "system", label: "端末に合わせる" },
  { value: "light", label: "明" },
  { value: "dark", label: "暗" },
];

type ThemeFieldProps = {
  // 保存してある明暗の設定
  theme: Theme;
};

// 設定の表示の欄。選んだら、そのまま保存する。保存できたら、根元が記録を読み直して全ての画面に当てる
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
          showToast({ message: "保存しました" });
        },
      },
    );
  };

  const bannerText = mutation.error === null ? null : errorMessage(mutation.error);

  return (
    <div className="flex flex-col gap-3">
      <Radio
        legend="表示"
        legendClassName="mb-3 text-subheading"
        name="theme"
        options={themeOptions}
        value={selected}
        onValueChange={save}
      />
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
    </div>
  );
}
