import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { cn } from "@learning-tree/ui/lib/utils";
import { useFolderSetup } from "./use-folder-setup";

const folderFieldId = "projects-root";
const folderErrorId = "projects-root-error";

// 作業フォルダを選ぶ画面。フォルダは OS のフォルダを選ぶ窓だけで選び、文字では打ち込ませない。判断は use-folder-setup.ts
export function FolderSetupScreen() {
  const { folder, pick, save, saving, pickButtonRef, invalidFolder, fieldText, bannerText } = useFolderSetup();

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
        {/* デザインに無い画面なので、設定の作業フォルダの欄（Settings.dc.html）と同じく、名前の下に入力欄と「選ぶ」を横に並べる */}
        <div className="flex flex-col gap-2">
          <label htmlFor={folderFieldId} className="text-caption font-bold text-foreground">
            作業フォルダ
          </label>
          <div className="flex gap-2">
            <input
              id={folderFieldId}
              type="text"
              readOnly
              value={folder}
              placeholder="まだ選んでいません"
              aria-invalid={invalidFolder ? true : undefined}
              aria-describedby={invalidFolder ? folderErrorId : undefined}
              className={cn(
                "h-12 min-w-0 flex-1 rounded-md border border-input bg-background px-4 text-body text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring",
                invalidFolder && "border-destructive",
              )}
            />
            <Button
              ref={pickButtonRef}
              variant="outline"
              disabled={saving}
              // 見える文は設定の欄と同じく「選ぶ」だけにし、読み上げでは何を選ぶかを添える
              aria-label="作業フォルダを選ぶ"
              onClick={() => {
                void pick();
              }}
            >
              選ぶ
            </Button>
          </div>
          {fieldText === null ? null : (
            // FieldError は知らせの領域を持たない。フォーカスはボタンにあるので、Banner と同じく alert で読み上げさせる
            <div role="alert">
              <FieldError id={folderErrorId} message={`${fieldText.title}${fieldText.description}`} />
            </div>
          )}
        </div>
        <Button
          className="self-start"
          pending={saving}
          disabled={folder === ""}
          onClick={() => {
            void save();
          }}
        >
          保存して始める
        </Button>
      </div>
    </main>
  );
}
