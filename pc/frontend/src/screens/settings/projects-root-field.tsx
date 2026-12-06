import { useEffect, useRef, useState } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { showToast } from "@learning-tree/ui/components/toast";
import { cn } from "@learning-tree/ui/lib/utils";
import { errorCode, errorMessage } from "../../error-messages";
import { pickProjectsRoot, projectsRootKey } from "../../projects-root";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";
import { SettingsPanel } from "./settings-panel";

const headingId = "projects-root-heading";
const noteId = "projects-root-note";
const folderErrorId = "projects-root-error";
const invalidFolderCode = "APP_SETTING_INVALID_VALUE";

type ProjectsRootFieldProps = {
  // 保存してある作業フォルダの絶対パス
  projectsRoot: string;
};

// 保存の失敗と窓の失敗を、入力欄の下に出す誤り（書き込めないフォルダ）と Banner に出す誤りに分ける
function splitErrors(saveError: unknown, pickError: unknown) {
  const invalidFolder = errorCode(saveError) === invalidFolderCode;
  const bannerError = invalidFolder ? pickError : (saveError ?? pickError);
  return {
    fieldText: invalidFolder ? errorMessage(saveError) : null,
    bannerText: bannerError === null ? null : errorMessage(bannerError),
  };
}

// 設定の作業フォルダの区画。デザインどおり、入力欄の横に「選ぶ」を置く。OS のフォルダを選ぶ窓で選んだら、そのまま保存する
export function ProjectsRootField({ projectsRoot }: ProjectsRootFieldProps) {
  const [pickError, setPickError] = useState<unknown>(null);
  const mutation = useUpdateAppSettingMutation();
  const pickButtonRef = useRef<HTMLButtonElement>(null);
  const wasPending = useRef(false);

  // 保存の間はボタンが押せなくなり、フォーカスが外れる。保存が終わったら、成功でも失敗でもボタンに戻す
  useEffect(() => {
    if (wasPending.current && !mutation.isPending) {
      pickButtonRef.current?.focus();
    }
    wasPending.current = mutation.isPending;
  }, [mutation.isPending]);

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
    mutation.mutate(
      { key: projectsRootKey, value: picked },
      {
        onSuccess: () => {
          showToast({ message: "保存しました" });
        },
      },
    );
  };

  const { fieldText, bannerText } = splitErrors(mutation.error, pickError);
  const invalidFolder = fieldText !== null;
  // 断られている間は、入力欄に断られたパスを出す。記録は今の作業フォルダのままなので、そのことを誤りの文に添える
  const shownFolder = (invalidFolder ? mutation.variables?.value : undefined) ?? projectsRoot;

  return (
    <SettingsPanel headingId={headingId} title="作業フォルダ">
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <div className="flex flex-col gap-2">
        <div className="flex gap-2">
          <input
            type="text"
            readOnly
            value={shownFolder}
            aria-labelledby={headingId}
            aria-invalid={invalidFolder ? true : undefined}
            aria-describedby={invalidFolder ? `${folderErrorId} ${noteId}` : noteId}
            className={cn(
              "h-12 min-w-0 flex-1 rounded-md border border-input bg-background px-4 text-body text-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring",
              invalidFolder && "border-destructive",
            )}
          />
          <Button
            ref={pickButtonRef}
            variant="outline"
            pending={mutation.isPending}
            // 見える文はデザインどおり「選ぶ」だけにし、読み上げでは何を選ぶかを添える
            aria-label="作業フォルダを選ぶ"
            onClick={() => {
              void pickAndSave();
            }}
          >
            選ぶ
          </Button>
        </div>
        {fieldText === null ? null : (
          // FieldError は知らせの領域を持たない。フォーカスはボタンにあるので、Banner と同じく alert で読み上げさせる
          <div role="alert">
            <FieldError
              id={folderErrorId}
              message={`${fieldText.title}${fieldText.description}作業フォルダは ${projectsRoot} のままです。`}
            />
          </div>
        )}
        <p id={noteId} className="text-label text-muted-foreground">
          変えても、今あるプロジェクトのフォルダは動かしません。新しく作るプロジェクトから新しい場所を使います。
        </p>
      </div>
    </SettingsPanel>
  );
}
