import { AppSettingFields } from "./app-setting-fields";

// 設定の画面。今は作成の AI（作業フォルダを含む）・既定の値・表示の区画だけを出す。並びはデザインどおり、作成の AI を先に、表示を最後にする
export function SettingsScreen() {
  return (
    <div className="flex flex-col gap-6 p-8">
      <h1 className="text-title">設定</h1>
      <div className="flex w-full max-w-215 flex-col gap-6">
        <AppSettingFields />
      </div>
    </div>
  );
}
