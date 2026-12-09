import { AppSettingFields } from "./app-setting-fields";
import { YouTubeAccountField } from "./youtube-account-field";

// 設定の画面。今は作成の AI（作業フォルダを含む）・既定の値・表示・YouTube の区画だけを出す。並びはデザインどおり、作成の AI を先に、
// 表示をその後にする。YouTube の区画はデザインに無いので、ui.md の項目の並び（YouTube のアカウントは終わりのほう）に合わせて最後に置く。
// アプリの設定とは別に読むので、アプリの設定を読めないときも出す
export function SettingsScreen() {
  return (
    <div className="flex flex-col gap-6 p-8">
      <h1 className="text-title">設定</h1>
      <div className="flex w-full max-w-215 flex-col gap-6">
        <AppSettingFields />
        <YouTubeAccountField />
      </div>
    </div>
  );
}
