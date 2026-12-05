import { Dialogs } from "@wailsio/runtime";
import { useState } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { showToast } from "@learning-tree/ui/components/toast";
import { cn } from "@learning-tree/ui/lib/utils";
import { errorCode, errorMessage } from "../../error-messages";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";

const folderFieldId = "projects-root";
const folderErrorId = "projects-root-error";
const invalidFolderCode = "APP_SETTING_INVALID_VALUE";

// Wails v3 の Windows の取り消し（ErrorCancelled）の文。中核はエラーを
// "Invalid dialog call: Dialog.OpenFile failed, error getting selection: cancelled by user" の文だけで返し、型や符号は付けない
const dialogCancelledSuffix = "cancelled by user";

function isDialogCancelled(error: unknown): boolean {
  return error instanceof Error && error.message.endsWith(dialogCancelledSuffix);
}

type FolderSetupScreenProps = {
  // 保存する設定の名前
  projectsRootKey: string;
};

// 作業フォルダを選ぶ画面。フォルダは OS のフォルダを選ぶ窓だけで選び、文字では打ち込ませない
export function FolderSetupScreen({ projectsRootKey }: FolderSetupScreenProps) {
  const [folder, setFolder] = useState("");
  const [pickError, setPickError] = useState<unknown>(null);
  const mutation = useUpdateAppSettingMutation();

  const pickFolder = async () => {
    setPickError(null);
    try {
      const picked = await Dialogs.OpenFile({
        Title: "作業フォルダを選ぶ",
        ButtonText: "選ぶ",
        CanChooseDirectories: true,
        CanChooseFiles: false,
        CanCreateDirectories: true,
      });
      // 窓を閉じただけのとき、macOS は空の文字を返す。選び直しにせず、前の選択を残す
      if (picked !== "") {
        setFolder(picked);
        mutation.reset();
      }
    } catch (error) {
      // Windows は窓を閉じると取り消しのエラーで返す。macOS の空の文字と同じく何もしない
      if (!isDialogCancelled(error)) {
        setPickError(error);
      }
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
            <FieldError id={folderErrorId} message={`${fieldText.title}${fieldText.description}`} />
          )}
        </div>
        <div className="flex gap-3">
          <Button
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
