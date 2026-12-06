import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode, errorMessage } from "../../error-messages";
import { pickProjectsRoot, projectsRootKey } from "../../projects-root";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";

const invalidFolderCode = "APP_SETTING_INVALID_VALUE";

// 設定の作業フォルダの区画の判断。OS のフォルダを選ぶ窓で選んだら、そのまま保存する。
// 保存の失敗と窓の失敗を、入力欄の下に出す誤り（書き込めないフォルダ）と Banner に出す誤りに分ける。
// 保存の間はボタンが押せなくなり、フォーカスが外れる。保存が終わったら、成功でも失敗でもボタンに戻す
export function useProjectsRoot(projectsRoot: string) {
  const [pickError, setPickError] = useState<unknown>(null);
  // 保存している間。ボタンを押せなくするのに使う。保存が終わったら flushSync で押せるように描いてからフォーカスを戻すため、
  // mutation の isPending（描き直すのは TanStack Query が後で知らせたとき）ではなく、この区画の状態で持つ
  const [saving, setSaving] = useState(false);
  const mutation = useUpdateAppSettingMutation();
  const pickButtonRef = useRef<HTMLButtonElement>(null);

  const pickAndSave = async () => {
    setPickError(null);
    // 窓を開き直す・閉じる・同じフォルダを選ぶ、のどれでも前の誤りを残さない
    mutation.reset();
    let picked: string | null;
    try {
      picked = await pickProjectsRoot();
    } catch (error) {
      setPickError(error);
      return;
    }
    // 窓を閉じたときと、今と同じフォルダを選んだときは何もしない
    if (picked === null || picked === projectsRoot) {
      return;
    }
    setSaving(true);
    try {
      await mutation.mutateAsync({ key: projectsRootKey, value: picked });
      showToast({ message: "保存しました" });
    } catch {
      // 誤りは mutation.error から出す
    }
    flushSync(() => {
      setSaving(false);
    });
    pickButtonRef.current?.focus();
  };

  const invalidFolder = errorCode(mutation.error) === invalidFolderCode;
  const bannerError = invalidFolder ? pickError : (mutation.error ?? pickError);

  return {
    pickAndSave,
    saving,
    pickButtonRef,
    invalidFolder,
    // 入力欄の下に出す誤り。無ければ null
    fieldText: invalidFolder ? errorMessage(mutation.error) : null,
    // Banner に出す誤り。無ければ null
    bannerText: bannerError === null ? null : errorMessage(bannerError),
    // 入力欄に出すパス。断られている間は断られたパスを出す（記録は今の作業フォルダのまま）
    shownFolder: (invalidFolder ? mutation.variables?.value : undefined) ?? projectsRoot,
  };
}
