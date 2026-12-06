import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode, errorMessage } from "../../error-messages";
import { pickProjectsRoot, projectsRootKey } from "../../projects-root";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";

const invalidFolderCode = "APP_SETTING_INVALID_VALUE";

// 作業フォルダを選ぶ画面の判断。OS のフォルダを選ぶ窓で選んだフォルダを覚え、「保存して始める」で保存する。
// 保存の失敗と窓の失敗を、入力欄の下に出す誤り（書き込めないフォルダ）と Banner に出す誤りに分ける。
// 保存の間はボタンが押せなくなり、フォーカスが外れる。失敗して画面に残ったら、選び直せるように「フォルダを選ぶ」へ戻す
export function useFolderSetup() {
  const [folder, setFolder] = useState("");
  const [pickError, setPickError] = useState<unknown>(null);
  // 保存している間。ボタンを押せなくするのに使う。失敗したときに flushSync で押せるように描いてからフォーカスを戻すため、
  // mutation の isPending（描き直すのは TanStack Query が後で知らせたとき）ではなく、この画面の状態で持つ
  const [saving, setSaving] = useState(false);
  const mutation = useUpdateAppSettingMutation();
  const pickButtonRef = useRef<HTMLButtonElement>(null);

  const pick = async () => {
    setPickError(null);
    try {
      const picked = await pickProjectsRoot();
      // 窓を閉じただけのときは、選び直しにせず前の選択を残す
      if (picked !== null) {
        setFolder(picked);
        mutation.reset();
      }
    } catch (error) {
      setPickError(error);
    }
  };

  const save = async () => {
    setSaving(true);
    try {
      await mutation.mutateAsync({ key: projectsRootKey, value: folder });
    } catch {
      // 誤りは mutation.error から出す
      flushSync(() => {
        setSaving(false);
      });
      pickButtonRef.current?.focus();
      return;
    }
    setSaving(false);
    showToast({ message: "保存しました" });
  };

  const invalidFolder = errorCode(mutation.error) === invalidFolderCode;
  const bannerError = invalidFolder ? pickError : (mutation.error ?? pickError);

  return {
    folder,
    pick,
    save,
    saving,
    pickButtonRef,
    invalidFolder,
    // 入力欄の下に出す誤り。無ければ null
    fieldText: invalidFolder ? errorMessage(mutation.error) : null,
    // Banner に出す誤り。無ければ null
    bannerText: bannerError === null ? null : errorMessage(bannerError),
  };
}
