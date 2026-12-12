import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";

export type AppSettingChoiceOptions = {
  // 保存する設定の名前（app_settings の key）
  settingKey: string;
  // 記録にある値。保存していなければ、その設定の既定の値
  saved: string;
  // 保存できたときの知らせの文
  savedText: (value: string) => string;
};

// 設定の画面の、選んだらそのまま保存する欄（既定の AI・既定の書き出し・キューを自動で進める）の判断。
// 保存できたら知らせ、失敗したら選択を記録の値に戻して誤りを Banner に出す（明暗の欄と同じ動き）
export function useAppSettingChoice({ settingKey, saved, savedText }: AppSettingChoiceOptions) {
  const mutation = useUpdateAppSettingMutation();

  const save = (value: string) => {
    mutation.reset();
    mutation.mutate(
      { key: settingKey, value },
      {
        onSuccess: () => {
          showToast({ message: savedText(value) });
        },
      },
    );
  };

  return {
    // 保存の間は選んだ値を出す。失敗したら記録の値に戻す
    selected: mutation.isPending ? mutation.variables.value : saved,
    save,
    bannerText: mutation.error === null ? null : errorMessage(mutation.error),
  };
}
