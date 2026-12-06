import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useRef, useState } from "react";
import { flushSync } from "react-dom";
import type {
  AgentConnectionResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { showToast } from "@learning-tree/ui/components/toast";
import { agentLabel, connectionStateLabel, toConnectionState } from "../../agent-connection";
import { agents, isAgent } from "../../agents";
import type { Agent } from "../../agents";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { requestListQueryOptions, useSwitchAgentRequestMutation } from "../../queries/request";

// 待ちの依頼の「AIを変える」の判断（ui.md の「作成キュー」の「AIを変える（待ちの作成の依頼だけ）」と、
// 設計書の判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。部品はこの答えを見せるだけ

export type QueueAgentSwitchOptions = {
  // 選んでいる依頼。待ちで、作成の AI を持つ依頼の間だけ変えられる
  request: RequestResponse;
};

// 開いている間の選択。revision と base は、開いたとき（REVISION_CONFLICT の後は読み直したとき）の依頼の版と作成の AI
type Draft = { revision: number; base: Agent; choice: Agent };

// 今と同じ AI を選んでいて「保存する」を押せない理由
export const unchangedNoteText = "今と違うAIを選ぶと保存できます";

// つながっていない AI を選んだときのこと（設計書の「選んだAIとつながらないときは依頼を待ちのまま残し、自動でもう一方のAIへ移さない」）
export const disconnectedNoteText =
  "選んだAIとつながるまで、この依頼は待ちのまま残ります。もう一方のAIへは移りません。";

// 待ちでなくなって変えられなかったときの文（ui.md の「STATE_CONFLICTは「状態が変わりました」と示して読み直す」）
const stateConflictText: ErrorText = {
  title: "状態が変わりました。",
  description: "作成キューを読み直しました。作成のAIを変えられるのは待ちの依頼だけです。",
};

// ほかの画面で作成の AI が変えられていたときの文。読み直した AI を今の AI として示し、選んだものは残す
function agentChangedText(latest: Agent): ErrorText {
  return {
    title: "別の画面で作成のAIが変わりました。",
    description: `今は ${agentLabel(latest)} です。選んだAIはそのまま残しています。保存すると、選んだAIに変えます。`,
  };
}

// 選択肢と、それぞれのつながりの状態（設計書の判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
// つながっていない AI も選べる。disconnected は、つながっていないかつないでいる途中のとき。つながりを読めていなければ何も添えない
export function agentOptions(connections: readonly AgentConnectionResponse[] | undefined) {
  return agents.map((agent) => {
    const found = connections?.find((c) => c.agent === agent.value);
    const state = found === undefined ? null : toConnectionState(found.state);
    return {
      value: agent.value,
      label: agent.label,
      description: state === null ? undefined : connectionStateLabel(state),
      disconnected: state !== null && state !== "connected",
    };
  });
}

// 誤りの後のフォーカスの行き先。choice は選んでいる AI の丸
type FocusTarget = "choice" | "save" | "closedBanner";

// 送るのは開いたときの版にする。開いている間に別の画面で変わったら REVISION_CONFLICT になり、読み直した版へ進める。
// AI も変えられていたら、選んだものは残したまま、今の AI を示す（もう一度保存すれば選んだ AI に変わる）。
// 処理役が先に取り出した（STATE_CONFLICT）ときは、もう変えられないので閉じ、誤りを右の枠に残して、その文へフォーカスを移す。
// 保存の間は「保存する」が押せなくなりフォーカスが外れるので、終わったら flushSync で描いてから、誤りに合う所へ移す。
// 読み直した AI が選んだものと同じになり「保存する」が押せないときは、選んでいる丸へ移す（rules 10.10）
export function useQueueAgentSwitch({ request }: QueueAgentSwitchOptions) {
  const queryClient = useQueryClient();
  const mutation = useSwitchAgentRequestMutation();
  const { data: connections } = useQuery(agentConnectionListQueryOptions());
  const [draft, setDraft] = useState<Draft | null>(null);
  const [saving, setSaving] = useState(false);
  // モーダルの中の Banner に出す誤り
  const [error, setError] = useState<ErrorText | null>(null);
  // 閉じた後に右の枠に残す誤り
  const [closedError, setClosedError] = useState<ErrorText | null>(null);
  const choiceGroup = useRef<HTMLDivElement | null>(null);
  const saveButton = useRef<HTMLButtonElement | null>(null);
  const banner = useRef<HTMLDivElement | null>(null);
  const unchangedNoteId = useId();
  const currentAgent = isAgent(request.agent) ? request.agent : null;
  const switchable = request.state === "waiting" && currentAgent !== null;
  const unchanged = draft === null || draft.choice === draft.base;

  const options = agentOptions(connections);
  const choiceDisconnected = options.find((option) => option.value === draft?.choice)?.disconnected ?? false;

  // 選択肢を包む要素に付ける ref。開いたときに選んでいる丸へ移すのは、dialog の showModal に任せる（autofocus の丸へ移す）。
  // 子の ref は dialog の ref より先に走るので、showModal の前に属性が付く
  const choiceRef = (element: HTMLDivElement | null) => {
    choiceGroup.current = element;
    element?.querySelector<HTMLInputElement>("input:checked")?.setAttribute("autofocus", "");
  };

  const focusChoice = () => {
    choiceGroup.current?.querySelector<HTMLInputElement>("input:checked")?.focus();
  };

  const open = () => {
    if (!switchable || currentAgent === null) {
      return;
    }
    setDraft({ revision: request.revision, base: currentAgent, choice: currentAgent });
    setError(null);
    setClosedError(null);
  };

  const close = () => {
    if (saving) {
      return;
    }
    setDraft(null);
  };

  // 読み直した一覧から、今の依頼を取る
  const findLatest = () =>
    queryClient.getQueryData(requestListQueryOptions().queryKey)?.find((r) => r.id === request.id);

  // 失敗の答えを、Banner・閉じて右の枠に残す、に分けて描き、フォーカスの行き先を返す
  const applyError = (error_: unknown, current: Draft): FocusTarget => {
    const code = errorCode(error_);
    if (code === "STATE_CONFLICT") {
      setDraft(null);
      setClosedError(stateConflictText);
      return "closedBanner";
    }
    if (code === "REVISION_CONFLICT") {
      const latest = findLatest();
      if (latest !== undefined && isAgent(latest.agent)) {
        setDraft({ ...current, revision: latest.revision, base: latest.agent });
        if (latest.agent !== current.base) {
          setError(agentChangedText(latest.agent));
          return latest.agent === current.choice ? "choice" : "save";
        }
      }
    }
    setError(errorMessage(error_));
    return code === "REQUEST_INVALID_AGENT" ? "choice" : "save";
  };

  const submit = async () => {
    if (draft === null || saving || unchanged) {
      return;
    }
    setError(null);
    setSaving(true);
    let target: FocusTarget | null = null;
    try {
      await mutation.mutateAsync({ requestId: request.id, expectedRevision: draft.revision, agent: draft.choice });
      showToast({ message: `作成のAIを ${agentLabel(draft.choice)} に変えました` });
    } catch (error_) {
      target = applyError(error_, draft);
    }
    flushSync(() => {
      setSaving(false);
      if (target === null) {
        // 閉じると、dialog の close が開く前の場所（「AIを変える」）へフォーカスを戻す
        setDraft(null);
      }
    });
    if (target === "choice") {
      focusChoice();
    } else if (target === "save") {
      saveButton.current?.focus();
    } else if (target === "closedBanner") {
      banner.current?.focus();
    }
  };

  return {
    switchable,
    open,
    dialogOpen: draft !== null,
    options,
    choice: draft?.choice ?? currentAgent ?? "claude_code",
    choose: (value: string) => {
      if (!isAgent(value)) {
        return;
      }
      setDraft((prev) => (prev === null ? prev : { ...prev, choice: value }));
    },
    choiceRef,
    choiceDisconnected,
    error,
    // 今と同じ AI のときは「保存する」を押せなくし、理由の文（unchangedNoteId）に結ぶ
    unchanged,
    unchangedNoteId,
    saveButtonRef: saveButton,
    submit,
    close,
    saving,
    closedError,
    bannerRef: banner,
  };
}
