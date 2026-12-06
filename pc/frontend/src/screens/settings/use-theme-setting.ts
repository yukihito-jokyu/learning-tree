import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";
import type { Theme } from "../../theme";
import { themeKey, toTheme } from "../../theme";

export const themeOptions: ReadonlyArray<{ value: Theme; label: string }> = [
  { value: "system", label: "端末に合わせる" },
  { value: "light", label: "明" },
  { value: "dark", label: "暗" },
];

// 設定の表示の区画の判断。選んだら、そのまま保存する。保存できたら、main.tsx の watchTheme が記録を読み直して全ての画面に当てる
export function useThemeSetting(theme: Theme) {
  const mutation = useUpdateAppSettingMutation();

  const save = (value: string) => {
    mutation.reset();
    mutation.mutate(
      { key: themeKey, value },
      {
        onSuccess: () => {
          // 文はデザインの前半に合わせる。後半の「開き直すと…」は付けない（保存の後にすぐ全ての画面に当てるため）
          const label = themeOptions.find((option) => option.value === toTheme(value))?.label ?? value;
          showToast({ message: `表示を「${label}」にしました` });
        },
      },
    );
  };

  return {
    // 保存の間は選んだ値を出す。失敗したら記録の値に戻す
    selected: mutation.isPending ? toTheme(mutation.variables.value) : theme,
    save,
    bannerText: mutation.error === null ? null : errorMessage(mutation.error),
  };
}
