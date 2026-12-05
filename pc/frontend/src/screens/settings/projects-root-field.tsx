import { useState } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { showToast } from "@learning-tree/ui/components/toast";
import { cn } from "@learning-tree/ui/lib/utils";
import { errorCode, errorMessage } from "../../error-messages";
import { pickProjectsRoot, projectsRootKey } from "../../projects-root";
import { useUpdateAppSettingMutation } from "../../queries/app-setting";

const headingId = "projects-root-heading";
const noteId = "projects-root-note";
const folderErrorId = "projects-root-error";
const invalidFolderCode = "APP_SETTING_INVALID_VALUE";

type ProjectsRootFieldProps = {
  // 保存してある作業フォルダの絶対パス
  projectsRoot: string;
};

// 設定の作業フォルダの欄。OS のフォルダを選ぶ窓で選んだら、そのまま保存する
export function ProjectsRootField({ projectsRoot }: ProjectsRootFieldProps) {
  const [pickError, setPickError] = useState<unknown>(null);
  const mutation = useUpdateAppSettingMutation();

  const pickAndSave = async () => {
    setPickError(null);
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

  const invalidFolder = errorCode(mutation.error) === invalidFolderCode;
  const bannerError = invalidFolder ? pickError : (mutation.error ?? pickError);
  const fieldText = invalidFolder ? errorMessage(mutation.error) : null;
  const bannerText = bannerError === null ? null : errorMessage(bannerError);

  return (
    <section aria-labelledby={headingId} className="flex flex-col gap-3">
      <h2 id={headingId} className="text-subheading">
        作業フォルダ
      </h2>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <div className="flex flex-col gap-2">
        <input
          type="text"
          readOnly
          value={projectsRoot}
          aria-labelledby={headingId}
          aria-invalid={invalidFolder ? true : undefined}
          aria-describedby={invalidFolder ? `${folderErrorId} ${noteId}` : noteId}
          className={cn(
            "h-12 w-full rounded-md border border-input bg-background px-4 text-body text-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring",
            invalidFolder && "border-destructive",
          )}
        />
        {fieldText === null ? null : (
          <FieldError id={folderErrorId} message={`${fieldText.title}${fieldText.description}`} />
        )}
        <p id={noteId} className="text-label text-muted-foreground">
          変えても、今あるプロジェクトのフォルダは動かしません。新しく作るプロジェクトから新しい場所を使います。
        </p>
      </div>
      <div>
        <Button
          variant="outline"
          pending={mutation.isPending}
          onClick={() => {
            void pickAndSave();
          }}
        >
          フォルダを選ぶ
        </Button>
      </div>
    </section>
  );
}
