import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useReparentVideoMutation } from "../../queries/video";
import { focusWhenOpen, splitFieldError } from "./video-create-fields";
import { cutTimeError, cuttable, parseCutInput } from "./video-cut-fields";
import { formatPlayTime } from "./use-video-player";

// fieldCodes は、欄の下に出す誤りのコードと、その欄。付け替え先が自分か子孫（CYCLE）と、見つからない ID の形は付け替え先の欄に出す
const fieldCodes = {
  CYCLE: "parent",
  VIDEO_INVALID_PARENT_VIDEO_ID: "parent",
  VIDEO_INVALID_CUT_TIME_MS: "time",
} as const;

type ReparentField = (typeof fieldCodes)[keyof typeof fieldCodes];

// reparentChoices は、派生 video の付け替え先に選べる動画（ui.md の「付け替え先の選択肢から自分自身と自分の子孫を除く」）。
// 切り出せる（完了で長さのある）動画だけにし、今の切り出し元を先頭に、ほかは一覧の順（作った順）に並べる（デザインの並び）
export function reparentChoices(videos: readonly VideoResponse[], video: VideoResponse): VideoResponse[] {
  const blocked = new Set([video.id]);
  // 親が子より先に並ぶとは限らないので、増えなくなるまでたどる
  for (let grew = true; grew;) {
    grew = false;
    for (const v of videos) {
      if (v.parentVideoId !== null && blocked.has(v.parentVideoId) && !blocked.has(v.id)) {
        blocked.add(v.id);
        grew = true;
      }
    }
  }
  const choices = videos.filter((v) => !blocked.has(v.id) && cuttable(v));
  const current = choices.filter((v) => v.id === video.parentVideoId);
  return [...current, ...choices.filter((v) => v.id !== video.parentVideoId)];
}

// currentCutText は、今の切り出し元と時刻の文（「第1回 fmt の 2:14 から」）。切り出し元が一覧に無ければ時刻だけ
function currentCutText(videos: readonly VideoResponse[], video: VideoResponse): string {
  const current = videos.find((v) => v.id === video.parentVideoId);
  const time = formatPlayTime(video.cutTimeMs ?? 0);
  return current === undefined ? `${time} から` : `${current.title} の ${time} から`;
}

export type VideoReparentOptions = {
  // 付け替える派生。マップを読み直したら新しい版で渡し直す
  video: VideoResponse;
  // プロジェクトの動画の一覧（付け替え先の選択肢と、今の切り出し元の題に使う）
  videos: readonly VideoResponse[];
  // 付け替えた後と、やめたときに呼ぶ
  onClose: () => void;
};

// 切り出し元を付け替えるモーダルの判断（ui.md の「動画のメニュー」の付け替え）。付け替え先と時刻の欄の値、送る前の時刻の検査、
// 誤りを欄の下と Banner に分けること、フォーカスの行き先を持つ。開くと付け替え先の欄へ移り、誤りは該当の欄へ戻す。
// 付け替えたら知らせて閉じる。送るときの版は、そのときの video の版にする（版が違って断られた後は、読み直した新しい版で送り直せる）
export function useVideoReparent({ video, videos, onClose }: VideoReparentOptions) {
  const mutation = useReparentVideoMutation();
  const choices = reparentChoices(videos, video);
  const [chosenId, setChosenId] = useState(video.parentVideoId ?? "");
  const [time, setTime] = useState(() => formatPlayTime(video.cutTimeMs ?? 0));
  // 送る前の検査をしたか。した後は、直すたびに欄の下の文を直す
  const [checked, setChecked] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const parentInput = useRef<HTMLSelectElement | null>(null);
  const timeRef = useRef<HTMLInputElement>(null);

  // 付け替え先の欄に付ける ref。開いたときに付け替え先の欄へ移す。同じ関数のままにして、描き直すたびにフォーカスを奪わないようにする
  const parentRef = useCallback((element: HTMLSelectElement | null) => {
    parentInput.current = element;
    if (element !== null) {
      focusWhenOpen(element);
    }
  }, []);

  // 読み直して選んでいた動画が選べなくなったら（削除されたなど）、先頭の動画を選んでいることにする
  const selected = choices.find((v) => v.id === chosenId) ?? choices[0];
  const durationMs = selected?.durationMs ?? 0;

  const { field, fieldText, bannerText } = splitFieldError<ReparentField>(error, fieldCodes);
  const savedError = (target: ReparentField) => (field === target ? fieldText : undefined);
  const timeRuleText = checked ? (cutTimeError(time, durationMs) ?? undefined) : undefined;

  // 送る。form の既定の送信を止めるのは部品
  const submit = async () => {
    const cutTimeMs = parseCutInput(time);
    if (selected === undefined) {
      return;
    }
    if (cutTimeMs === null || cutTimeError(time, durationMs) !== null) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setChecked(true);
        setError(null);
      });
      timeRef.current?.focus();
      return;
    }
    setChecked(false);
    setError(null);
    try {
      await mutation.mutateAsync({
        videoId: video.id,
        newParentVideoId: selected.id,
        newCutTimeMs: cutTimeMs,
        expectedRevision: video.revision,
      });
      showToast({ message: `「${video.title}」を付け替えました` });
      onClose();
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      const failed = splitFieldError<ReparentField>(error_, fieldCodes).field;
      if (failed !== undefined) {
        (failed === "parent" ? parentInput : timeRef).current?.focus();
      }
    }
  };

  return {
    choices,
    parentId: selected?.id ?? "",
    changeParentId: setChosenId,
    time,
    changeTime: setTime,
    currentText: currentCutText(videos, video),
    parentRef,
    timeRef,
    parentError: savedError("parent"),
    // 送る前の検査に落ちたときは、中核の答えより先に欄の下に出す
    timeError: timeRuleText ?? savedError("time"),
    bannerText,
    pending: mutation.isPending,
    submit,
  };
}
