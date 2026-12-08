import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useNavigate } from "@tanstack/react-router";
import { showToast } from "@learning-tree/ui/components/toast";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agents } from "../../agents";
import { useCreateRequestMutation } from "../../queries/request";
import { useAgentModel } from "./use-agent-model";
import { fixBannerText } from "./use-video-fix";
import { splitFieldError } from "./video-create-fields";

// 直したいことが空のまま頼んだときに、欄の下に出す文（ui.md の「手直し（PCアプリ）」の「指示は1文字以上」）
export const instructionEmptyText = "直したいことを入れてください。";

// 場面の欄で直した文を保存していない間に、「頼む」の下に出す文。頼むと作成の AI が保存した動画のフォルダを直すので、
// 保存していない直しは消えるか、後の保存が REVISION_CONFLICT で断られる（人が決めた（2026-12-08、PR #227 の質問で答えた））
export const unsavedFixText = "直した文を保存してから頼んでください。";

// 欄の下に出す、中核の誤りのコードとその欄
const fieldCodes = {
  REQUEST_INVALID_INSTRUCTION: "instruction",
  REQUEST_INVALID_MODEL: "model",
} as const;

export type VideoInstructFixOptions = {
  projectId: string;
  // 直す完了の動画
  video: VideoResponse;
  // 設定の一覧（作成の AI とモデルの初めの選択に使う）
  settings: readonly AppSettingResponse[];
  // 作成の AI とのつながりの一覧（モデルの選択肢に、そのAIの今のモデルの一覧を使う）
  connections: readonly AgentConnectionResponse[];
  // 場面の欄で直した文を保存していないか。している間は頼めない（利用者が 2026-12-08 に PR #227 の質問で答えた）
  unsaved: boolean;
  // 頼んだ後に呼ぶ（モーダルを閉じる）
  onRequested: () => void;
};

// 直したいことを書いて手直しを頼む判断（ui.md の「手直し（PCアプリ）」の「直したいことの入力」「頼む」と、その横のモデルの選択）。
// この画面には AI を選ぶ欄が無く、依頼の AI は設定の既定にする。モデルの選択肢はその AI の今の一覧で、初めの選択はその AI の
// 既定のモデル（直す動画を作ったモデルは引き継がない）。空なら送らずに欄の下に誤りを出して欄へ移る。頼むと Toast の
// 「キューを見る」で作成キューへ移れるようにして閉じる。欄の誤り（指示文・モデル）は欄の下に出して欄へ移り、ほかは Banner に出す。
// 場面の欄で直した文を保存していない間は頼めず、先に保存するよう示す
export function useVideoInstructFix({
  projectId,
  video,
  settings,
  connections,
  unsaved,
  onRequested,
}: VideoInstructFixOptions) {
  const mutation = useCreateRequestMutation();
  const navigate = useNavigate();
  const [instruction, setInstruction] = useState("");
  // 空のまま頼もうとしたか。した後は、直すたびに欄の下の文を直す
  const [checked, setChecked] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const { agent, modelChoices, model, changeModel, sentModel } = useAgentModel(settings, connections);
  const instructionRef = useRef<HTMLTextAreaElement>(null);
  const modelRef = useRef<HTMLSelectElement>(null);

  const { field, fieldText } = splitFieldError(error, fieldCodes);
  const empty = instruction.trim() === "";
  // 中核が返した、直したいことの欄の誤り
  const instructionFieldText = field === "instruction" ? fieldText : undefined;

  const changeInstruction = (value: string) => {
    setError(null);
    setInstruction(value);
  };

  // 頼む。欄は保存の form の中にあるので、form の送信ではなく「頼む」を押したときに呼ぶ
  const submit = async () => {
    if (unsaved) {
      return;
    }
    if (empty) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setChecked(true);
        setError(null);
      });
      instructionRef.current?.focus();
      return;
    }
    setError(null);
    try {
      await mutation.mutateAsync({
        kind: "instruct_fix",
        projectId,
        templateId: "",
        title: "",
        description: "",
        parentVideoId: "",
        cutTimeMs: null,
        term: "",
        videoId: video.id,
        instruction,
        agent,
        model: sentModel,
      });
      showToast({
        message: `「${video.title}」の手直しを作成キューに入れました`,
        action: {
          label: "キューを見る",
          onClick: () => {
            void navigate({ to: "/queue" });
          },
        },
      });
      onRequested();
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      const failed = splitFieldError(error_, fieldCodes).field;
      if (failed !== undefined) {
        (failed === "model" ? modelRef : instructionRef).current?.focus();
      }
    }
  };

  return {
    instruction,
    changeInstruction,
    // 依頼を作る作成の AI の呼び名（設定の既定）
    agentLabel: agents.find((a) => a.value === agent)?.label ?? agent,
    modelChoices,
    model,
    changeModel: (value: string) => {
      setError(null);
      changeModel(value);
    },
    instructionRef,
    modelRef,
    instructionError: checked && empty ? instructionEmptyText : instructionFieldText,
    modelError: field === "model" ? fieldText : undefined,
    bannerText: error === null || field !== undefined ? null : fixBannerText(error, "頼んで"),
    // 頼めない理由（保存していない直しがあるとき）。null なら頼める
    blockedText: unsaved ? unsavedFixText : null,
    pending: mutation.isPending,
    submit,
  };
}
