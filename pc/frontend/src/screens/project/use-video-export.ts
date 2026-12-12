import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { showToast } from "@learning-tree/ui/components/toast";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { defaultExportFormats, defaultExportKey, toDefaultExport } from "../../default-export";
import { errorCode, errorMessage } from "../../error-messages";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { useExportVideoMutation } from "../../queries/video";

// 書き出す形式の選択肢（設計書の「書き出しを頼む」の formats）。並びと説明の文はデザインの BandMapD.dc.html の書き出すに合わせる
export const exportFormats = [
  { value: "mp4", label: "MP4", description: "声付きの動画" },
  { value: "pptx", label: "PowerPoint", description: "アニメーション付きのスライド" },
] as const;

const formatsCode = "REQUEST_INVALID_FORMATS";
// 形式を1つも選んでいないときに、形式の下に出す文（デザインの BandMapD.dc.html の書き出す）
export const formatsRuleText = "形式を1つ以上選んでください。";

export type VideoExportOptions = {
  // 書き出す完了の動画
  video: VideoResponse;
  // 頼んだ後と、やめたときに呼ぶ
  onClose: () => void;
};

// 動画を書き出すモーダルの判断（ui.md の「動画のメニュー」の書き出す）。選んだ形式、形式の誤り、Banner の誤り、
// フォーカスの行き先を持つ。形式を1つも選んでいなければ送らずに最初の形式へ移す。頼むと作成キューに入れたことを Toast で示し、
// Toast の「キューを見る」で作成キューの画面へ移れるようにして閉じる。書き出しが終わったことは、中核がアプリからの知らせで示す
export function useVideoExport({ video, onClose }: VideoExportOptions) {
  const mutation = useExportVideoMutation();
  const navigate = useNavigate();
  const settings = useQuery(appSettingListQueryOptions());
  // 選び直すまでは null にし、設定の既定の書き出し（ui.md の動画のメニュー）を選んでおく。
  // 設定を読み込む前に開いても、読み込んだ後の既定になるよう、開いたときの値を state に写さない
  const [picked, setPicked] = useState<readonly string[] | null>(null);
  const formats =
    picked ??
    defaultExportFormats(toDefaultExport(settings.data?.find((setting) => setting.key === defaultExportKey)?.value));
  const [error, setError] = useState<unknown>(null);
  const firstFormat = useRef<HTMLInputElement | null>(null);

  // 最初の形式の欄に付ける ref。開いたときにそこへ移すのは、dialog の showModal に任せる（autofocus の欄へ移す）
  const firstFormatRef = (element: HTMLInputElement | null) => {
    firstFormat.current = element;
    element?.setAttribute("autofocus", "");
  };

  const toggle = (format: string) => {
    setError(null);
    setPicked(
      formats.includes(format)
        ? formats.filter((value) => value !== format)
        : exportFormats.map((f) => f.value).filter((value) => value === format || formats.includes(value)),
    );
  };

  const empty = formats.length === 0;
  const code = errorCode(error);
  const savedText = error === null ? undefined : errorMessage(error);

  // 送る。form の既定の送信を止めるのは部品
  const submit = async () => {
    if (empty) {
      firstFormat.current?.focus();
      return;
    }
    setError(null);
    try {
      await mutation.mutateAsync({ videoId: video.id, formats: [...formats] });
      showToast({
        message: `「${video.title}」の書き出しを作成キューに入れました`,
        action: {
          label: "キューを見る",
          onClick: () => {
            void navigate({ to: "/queue" });
          },
        },
      });
      onClose();
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      if (errorCode(error_) === formatsCode) {
        firstFormat.current?.focus();
      }
    }
  };

  const formatsError = (): string | undefined => {
    if (empty) {
      return formatsRuleText;
    }
    return code === formatsCode && savedText !== undefined ? `${savedText.title}${savedText.description}` : undefined;
  };

  return {
    formats,
    toggle,
    firstFormatRef,
    formatsError: formatsError(),
    bannerText: code === formatsCode ? null : (savedText ?? null),
    pending: mutation.isPending,
    submit,
  };
}
