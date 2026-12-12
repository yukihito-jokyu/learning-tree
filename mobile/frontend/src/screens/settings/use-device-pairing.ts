import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { clearDeviceRejected } from "../../device-rejected";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { usePairDeviceMutation } from "../../queries/device";

const codePattern = /^[0-9]{6}$/u;
// 欄の下に出すコードの誤り（設計書の C026）。中核も同じ規則で断る（DEVICE_INVALID_CODE）
const codeFormatError = "6けたの数字を入れてください。";
// 欄の下に出す中核のコード。CODE_INVALID も欄の誤りとして示す（ui.md の保存結果の文を欄の下に出す。人が決めた（2026-12-09、PR #254 の質問で答えた））
const fieldErrorCodes = new Set(["DEVICE_INVALID_CODE", "CODE_INVALID"]);

// 前後と間の空白を除いて、6けたの数字かを確かめる（中核の device.ParseCode と同じ規則）
export function isPairingCode(value: string): boolean {
  return codePattern.test(value.replaceAll(/\s/gu, ""));
}

// 設定の「PC」の区画で、コードを入れて「つなぐ」を押したときの判断。
// 6けたの数字でなければ中核へ送らずに欄の下に示し、欄へ移る。一度押した後は、入れ直すたびに示し直す（デザインの PhoneRequest2.dc.html）。
// 取り次ぎ役がコードを断ったら欄の下に、ほかの失敗はフォームの上の Banner に示し、どちらも誤りを描いてから欄へ移る。
// つなげたら Toast を出す（文はデザインの「自宅のPCとつながりました」から、スマホが知らない PC の名前を除いた。人が決めた（2026-12-09、PR #254 の質問で答えた））
export function useDevicePairing() {
  const [code, setCode] = useState("");
  const [tried, setTried] = useState(false);
  const [failure, setFailure] = useState<unknown>(null);
  const mutation = usePairDeviceMutation();
  const codeInput = useRef<HTMLInputElement | null>(null);

  const failedCode = errorCode(failure);
  const failedOnField = failedCode !== undefined && fieldErrorCodes.has(failedCode);

  const codeError = (): string | undefined => {
    if (tried && !isPairingCode(code)) {
      return codeFormatError;
    }
    if (failure !== null && failedOnField) {
      return errorMessage(failure).title;
    }
    return undefined;
  };

  const banner: ErrorText | undefined = failure !== null && !failedOnField ? errorMessage(failure) : undefined;

  const codeRef = (element: HTMLInputElement | null) => {
    codeInput.current = element;
  };

  const changeCode = (value: string) => {
    setCode(value);
    // 前に断られた文は、入れ直したら消す
    setFailure(null);
  };

  // 誤りを描いてから欄へ移り、読み上げに誤りの文を結ぶ（pc-implement の rules 10.10）
  const showError = (update: () => void) => {
    flushSync(update);
    codeInput.current?.focus();
  };

  const pair = async () => {
    try {
      await mutation.mutateAsync({ code });
    } catch (error_) {
      showError(() => {
        setFailure(error_);
      });
      return;
    }
    setCode("");
    setTried(false);
    // つなげたら、断られた理由の帯を消す（人が決めた（2026-12-12、#318 の質問で答えた））
    clearDeviceRejected();
    showToast({ message: "PCとつながりました" });
  };

  const submit = () => {
    if (!isPairingCode(code)) {
      showError(() => {
        setTried(true);
      });
      return;
    }
    setFailure(null);
    void pair();
  };

  return { code, changeCode, codeRef, codeError: codeError(), banner, submit, pending: mutation.isPending };
}
