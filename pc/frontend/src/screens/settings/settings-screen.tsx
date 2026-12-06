import { AgentConnectionsField } from "./agent-connections-field";
import { AppSettingFields } from "./app-setting-fields";
import { DefaultsField } from "./defaults-field";

// 設定の画面。今は作成の AI・作業フォルダ・既定の値・表示の区画だけを出す。並びはデザインどおり、作成の AI を先に、表示を最後にする
// 作成の AI の接続は中核のメモリの状態なので、アプリの設定とは別に読む
export function SettingsScreen() {
  return (
    <div className="flex flex-col gap-6 p-8">
      <h1 className="text-title">設定</h1>
      <div className="flex w-full max-w-215 flex-col gap-6">
        <AgentConnectionsField />
        <AppSettingFields>
          <DefaultsField />
        </AppSettingFields>
      </div>
    </div>
  );
}
