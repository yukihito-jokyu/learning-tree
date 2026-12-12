import type { AppSettingResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { Banner } from "@learning-tree/ui/components/banner";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { agentLabel } from "../../agent-connection";
import { agents, defaultAgentKey, toDefaultAgent } from "../../agents";
import { useAppSettingChoice } from "./use-app-setting-choice";

type DefaultAgentFieldProps = {
  // 保存してある設定の一覧。既定の作成の AI を保存していなければ Claude Code にする
  settings: readonly AppSettingResponse[];
};

// 設定の作成の AI の区画の、既定の AI（ui.md の設定の「既定のAI（Claude Code・Codex）」）。デザインに無い欄なので、
// 同じ画面の表示の「明るさ」と同じく、名前の横に SegmentedControl を置く。選んだらそのまま保存する
export function DefaultAgentField({ settings }: DefaultAgentFieldProps) {
  const { selected, save, bannerText } = useAppSettingChoice({
    settingKey: defaultAgentKey,
    saved: toDefaultAgent(settings.find((setting) => setting.key === defaultAgentKey)?.value),
    savedText: (value) => `既定の AI を「${agentLabel(value)}」にしました`,
  });

  return (
    <>
      <div className="flex flex-wrap items-center gap-4">
        <span aria-hidden="true" className="flex-1 text-body font-bold">
          既定の AI
        </span>
        <SegmentedControl
          legend="既定の AI"
          name="default-agent"
          options={agents}
          value={toDefaultAgent(selected)}
          onValueChange={save}
          className="w-85 max-w-full"
        />
      </div>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
    </>
  );
}
