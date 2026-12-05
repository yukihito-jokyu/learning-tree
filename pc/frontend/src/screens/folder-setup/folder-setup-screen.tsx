import { useEffect, useRef, useState } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { showToast } from "@learning-tree/ui/components/toast";
import { cn } from "@learning-tree/ui/lib/utils";
import { errorCode, errorMessage } from "../../error-messages";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";
import { pickProjectsRoot, projectsRootKey } from "../../projects-root";

const folderFieldId = "projects-root";
const folderErrorId = "projects-root-error";
const invalidFolderCode = "APP_SETTING_INVALID_VALUE";

// 作業フォルダを選ぶ画面。フォルダは OS のフォルダを選ぶ窓だけで選び、文字では打ち込ませない
export function FolderSetupScreen() {
  const [folder, setFolder] = useState("");
  const [pickError, setPickError] = useState<unknown>(null);
  const mutation = useUpdateAppSettingMutation();
  const pickButtonRef = useRef<HTMLButtonElement>(null);
  const wasPending = useRef(false);

  // 保存の間はボタンが押せなくなり、フォーカスが外れる。失敗して画面に残ったら、選び直せるように「フォルダを選ぶ」へ戻す
  useEffect(() => {
    if (wasPending.current && !mutation.isPending) {
      pickButtonRef.current?.focus();
    }
    wasPending.current = mutation.isPending;
  }, [mutation.isPending]);

  const pickFolder = async () => {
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

  const save = () => {
    mutation.mutate(
      { key: projectsRootKey, value: folder },
      {
        onSuccess: () => {
          showToast({ message: "保存しました" });
        },
      },
    );
  };

  const invalidFolder = errorCode(mutation.error) === invalidFolderCode;
  const bannerError = invalidFolder ? pickError : (mutation.error ?? pickError);
  const fieldText = invalidFolder ? errorMessage(mutation.error) : null;
  const bannerText = bannerError === null ? null : errorMessage(bannerError);

  return (
    <main className="flex min-h-screen items-center justify-center bg-background p-8 text-foreground">
      <div className="flex w-full max-w-xl flex-col gap-6">
        <div className="flex flex-col gap-2">
          <h1 className="text-title">作業フォルダを選んでください</h1>
          <p className="text-body text-muted-foreground">
            プロジェクトのフォルダをここに作ります。あとで設定で変えられます。
          </p>
        </div>
        {bannerText === null ? null : (
          <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
        )}
        <div className="flex flex-col gap-2">
          <label htmlFor={folderFieldId} className="text-caption font-bold">
            選んだフォルダ
          </label>
          <input
            id={folderFieldId}
            type="text"
            readOnly
            value={folder}
            placeholder="まだ選んでいません"
            aria-invalid={invalidFolder ? true : undefined}
            aria-describedby={invalidFolder ? folderErrorId : undefined}
            className={cn(
              "h-12 w-full rounded-md border border-input bg-background px-4 text-body text-foreground outline-none placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring",
              invalidFolder && "border-destructive",
            )}
          />
          {fieldText === null ? null : (
            // FieldError は知らせの領域を持たない。フォーカスはボタンにあるので、Banner と同じく alert で読み上げさせる
            <div role="alert">
              <FieldError id={folderErrorId} message={`${fieldText.title}${fieldText.description}`} />
            </div>
          )}
        </div>
        <div className="flex gap-3">
          <Button
            ref={pickButtonRef}
            variant="outline"
            disabled={mutation.isPending}
            onClick={() => {
              void pickFolder();
            }}
          >
            フォルダを選ぶ
          </Button>
          <Button pending={mutation.isPending} disabled={folder === ""} onClick={save}>
            保存して始める
          </Button>
        </div>
      </div>
    </main>
  );
}
