import { useState } from "react";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentModels } from "../../agent-connection";
import { chosenModel, defaultModel, requestModelChoices } from "../../agent-models";
import { agentChoices, initialAgent } from "./video-create-fields";
import type { Agent } from "./video-create-fields";

// 動画を作る・ここから切り出すモーダルの、作成の AI とモデルの欄の判断（ui.md の「動画を作る・ここから切り出す」）。
// AI の初めの選択は設定の既定、モデルの初めの選択は選んだ AI の設定の既定にし、AI を変えたらモデルをそのAIの既定に戻す
export function useAgentModel(
  settings: readonly AppSettingResponse[],
  connections: readonly AgentConnectionResponse[],
) {
  const [agent, setAgent] = useState<Agent>(() => initialAgent(settings));
  // 空は「指定しない」
  const [pickedModel, setPickedModel] = useState(() => defaultModel(settings, initialAgent(settings)));
  // 選択肢は、選んだ AI の今の一覧から描くたびに作る。一覧が変わって選んだ値が無くなれば「指定しない」にする
  const modelChoices = requestModelChoices(agentModels(connections, agent), defaultModel(settings, agent));
  const model = chosenModel(modelChoices, pickedModel);

  const changeAgent = (next: Agent) => {
    setAgent(next);
    setPickedModel(defaultModel(settings, next));
  };

  return {
    // 作成の AI の選択肢と、つながっていない AI に添える文
    agentChoices: agentChoices(connections),
    agent,
    changeAgent,
    modelChoices,
    model,
    changeModel: setPickedModel,
    // 送るモデル。null は「指定しない（AIの既定）」
    sentModel: model === "" ? null : model,
  };
}
