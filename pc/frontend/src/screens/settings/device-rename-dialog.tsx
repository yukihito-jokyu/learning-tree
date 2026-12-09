import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { TextField } from "@learning-tree/ui/components/text-field";
import type { DeviceRenameOptions } from "./use-device-rename";
import { useDeviceRename } from "./use-device-rename";

// スマホの PC での名前を変えるモーダル。デザインの Settings.dc.html に無いので、動画の名前を変えるモーダル
// （video-rename-dialog.tsx）と同じ形にする（人が決めた（2026-12-09、PR #258 の質問で答えた））。判断は use-device-rename.ts
export function DeviceRenameDialog(options: DeviceRenameOptions) {
  const { name, changeName, nameRef, nameError, bannerText, pending, submit } = useDeviceRename(options);
  const { onClose } = options;

  return (
    <FormDialog open title="名前を変える" closeDisabled={pending} onClose={onClose} className="max-w-110">
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        className="flex flex-col gap-5"
      >
        {bannerText === null ? null : (
          <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
        )}
        <TextField
          ref={nameRef}
          label="スマホの名前"
          value={name}
          error={nameError}
          onChange={(event) => {
            changeName(event.target.value);
          }}
        />
        <p className="text-label text-muted-foreground">このPCの一覧での名前だけが変わります。</p>
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={pending}>
            変える
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
