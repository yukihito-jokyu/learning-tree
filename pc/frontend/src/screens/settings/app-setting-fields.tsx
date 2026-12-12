import { useQuery } from "@tanstack/react-query";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { projectsRootKey } from "../../projects-root";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { themeKey, toTheme } from "../../theme";
import { AgentConnectionsField } from "./agent-connections-field";
import { AgentSettingFields } from "./agent-setting-fields";
import { DefaultsField } from "./defaults-field";
import { SettingsLoadError } from "./settings-load-error";
import { ThemeField } from "./theme-field";

type AppSettingFieldsProps = {
  // 作成の AI の区画の次に置く区画（スマホから頼む）。アプリの設定とは別に読むので、読めないあいだも出す。
  // 型は作成の AI の区画の中身と同じ（React の部品の中身）
  afterAgents?: Parameters<typeof AgentConnectionsField>[0]["children"];
};

// 設定の画面の区画を、デザインの Settings.dc.html の並び（作成の AI・スマホから頼む・既定の値・表示）で出す。
// 作業フォルダとキューを自動で進めるはデザインどおり作成の AI の区画の中に置き、既定の AI もそこに置く。アプリの設定（表 app_settings）が読めないあいだと
// 読めなかったときも、作成の AI と取り次ぎ役の接続は別に読むので区画を残し、読めなかったことはその下に1つだけ出す
export function AppSettingFields({ afterAgents }: AppSettingFieldsProps) {
  const { data, error, isPending, refetch } = useQuery(appSettingListQueryOptions());

  if (isPending) {
    return (
      <>
        <AgentConnectionsField>
          <Skeleton className="h-20 w-full rounded-md" />
        </AgentConnectionsField>
        {afterAgents}
        <Skeleton className="h-28 w-full rounded-lg" />
      </>
    );
  }
  if (error !== null) {
    return (
      <>
        <AgentConnectionsField />
        {afterAgents}
        <SettingsLoadError
          error={error}
          onRetry={() => {
            void refetch();
          }}
        />
      </>
    );
  }
  // 作業フォルダが決まるまでは門が設定の画面を出さないので、ふつうは必ずある
  const projectsRoot = data.find((setting) => setting.key === projectsRootKey)?.value ?? "";
  const theme = toTheme(data.find((setting) => setting.key === themeKey)?.value);
  return (
    <>
      <AgentConnectionsField>
        <AgentSettingFields settings={data} projectsRoot={projectsRoot} />
      </AgentConnectionsField>
      {afterAgents}
      <DefaultsField settings={data} />
      <ThemeField theme={theme} />
    </>
  );
}
