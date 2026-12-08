import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { cn } from "@learning-tree/ui/lib/utils";
import { useProjectsRoot } from "./use-projects-root";

const fieldId = "projects-root";
const noteId = "projects-root-note";
const folderErrorId = "projects-root-error";

type ProjectsRootFieldProps = {
  // 保存してある作業フォルダの絶対パス
  projectsRoot: string;
};

// 設定の作業フォルダの欄。デザインの Settings.dc.html どおり、作成の AI の区画の中に置き、名前の下に入力欄と「選ぶ」を横に並べる。
// OS のフォルダを選ぶ窓で選んだら、そのまま保存する。判断は use-projects-root.ts
export function ProjectsRootField({ projectsRoot }: ProjectsRootFieldProps) {
  const { pickAndSave, saving, pickButtonRef, invalidFolder, fieldText, bannerText, shownFolder } =
    useProjectsRoot(projectsRoot);

  return (
    // 上の作成の AI ごとの欄と分けるため、細い線で区切る
    <div className="flex flex-col gap-2 border-t border-border pt-4">
      <label htmlFor={fieldId} className="text-caption font-bold text-foreground">
        作業フォルダ
      </label>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <div className="flex gap-2">
        <input
          id={fieldId}
          type="text"
          readOnly
          value={shownFolder}
          aria-invalid={invalidFolder ? true : undefined}
          aria-describedby={invalidFolder ? `${folderErrorId} ${noteId}` : noteId}
          className={cn(
            "h-12 min-w-0 flex-1 rounded-md border border-input bg-background px-4 text-body text-foreground outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring",
            invalidFolder && "border-destructive",
          )}
        />
        <Button
          ref={pickButtonRef}
          variant="outline"
          pending={saving}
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
  );
}
