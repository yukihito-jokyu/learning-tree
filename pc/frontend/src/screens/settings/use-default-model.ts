import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import type { AgentConnectionResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentLabel } from "../../agent-connection";
import { defaultModel, defaultModelKey, settingModelChoices } from "../../agent-models";
import { errorCode, errorMessage } from "../../error-messages";
import { appSettingListQueryOptions, useUpdateAppSettingMutation } from "../../queries/app-setting";

// 既定のモデルが今の一覧に無くて断られたときの文（ui.md の設定。APP_SETTING_INVALID_VALUE を key で読み替える）
export const invalidModelText = "このモデルは選べません。";

// 設定の作成の AI ごとの既定のモデルの判断。選んだら、そのまま保存する。そのAIの一覧が空のとき（つながっていない、
// または読めなかった）は、保存した値を示すだけで選べなくする（ui.md の設定）
export function useDefaultModel(connection: AgentConnectionResponse) {
  const { agent } = connection;
  const models = connection.models ?? [];
  const settings = useQuery(appSettingListQueryOptions());
  const mutation = useUpdateAppSettingMutation();
  const saved = defaultModel(settings.data ?? [], agent);
  const choices = settingModelChoices(models, saved);

  const save = (value: string) => {
    mutation.reset();
    mutation.mutate(
      { key: defaultModelKey(agent), value },
      {
        onSuccess: () => {
          const label = choices.find((c) => c.value === value)?.label ?? value;
          showToast({ message: `${agentLabel(agent)}の既定のモデルを「${label}」にしました` });
        },
      },
    );
  };

  const invalid = errorCode(mutation.error) === "APP_SETTING_INVALID_VALUE";
  return {
    choices,
    // 保存の間は選んだ値を出す。失敗したら記録の値に戻す
    selected: mutation.isPending ? mutation.variables.value : saved,
    // 設定を読み込むまでと、一覧が空のときは選べない
    disabled: settings.data === undefined || models.length === 0,
    save,
    fieldError: invalid ? invalidModelText : undefined,
    bannerText: mutation.error === null || invalid ? null : errorMessage(mutation.error),
  };
}
