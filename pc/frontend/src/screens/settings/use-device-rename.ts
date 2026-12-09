import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { DeviceResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import { useRenameDeviceMutation } from "../../queries/device";

const nameCode = "DEVICE_INVALID_NAME";
// 送る前の検査（設計書の「前後の空白を除いて1〜40文字」の空）に落ちたときに名前の欄の下に出す文
export const nameRuleText = "名前を入れてください。";

export type DeviceRenameOptions = {
  // 名前を変えるスマホ
  device: DeviceResponse;
  // 変えた後と「やめる」で呼ぶ
  onClose: () => void;
};

// スマホの PC での名前を変える窓の判断（設計書の「スマホを外す・名前を変える（PCから）」の op=rename）。動画の名前を変える窓
// （use-video-rename.ts）と同じく、欄の値、送る前の検査、誤りを欄の下と Banner に分けること、フォーカスの行き先を持つ
export function useDeviceRename({ device, onClose }: DeviceRenameOptions) {
  const mutation = useRenameDeviceMutation();
  const [name, setName] = useState(device.name);
  const [checked, setChecked] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const nameInput = useRef<HTMLInputElement | null>(null);

  // 名前の欄に付ける ref。開いたときに名前の欄へ移すのは、dialog の showModal に任せる（autofocus の欄へ移す）
  const nameRef = (element: HTMLInputElement | null) => {
    nameInput.current = element;
    element?.setAttribute("autofocus", "");
  };

  const empty = name.trim() === "";
  const code = errorCode(error);
  const savedText = error === null ? undefined : errorMessage(error);

  const submit = async () => {
    if (empty) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setChecked(true);
        setError(null);
      });
      nameInput.current?.focus();
      return;
    }
    setChecked(false);
    setError(null);
    try {
      const renamed = await mutation.mutateAsync({ deviceId: device.id, name });
      showToast({ message: `名前を「${renamed.name}」に変えました` });
      onClose();
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      if (errorCode(error_) === nameCode) {
        nameInput.current?.focus();
      }
    }
  };

  const nameError = (): string | undefined => {
    if (checked && empty) {
      return nameRuleText;
    }
    return code === nameCode && savedText !== undefined ? `${savedText.title}${savedText.description}` : undefined;
  };

  return {
    name,
    changeName: setName,
    nameRef,
    nameError: nameError(),
    bannerText: code === nameCode ? null : (savedText ?? null),
    pending: mutation.isPending,
    submit,
  };
}
