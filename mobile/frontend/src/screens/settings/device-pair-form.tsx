import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { useDevicePairing } from "./use-device-pairing";

// 「PC」の区画の、コードを入れてつなぐフォーム（デザインの PhoneRequest2.dc.html の設定の、つないでいないとき）
export function DevicePairForm() {
  const { code, changeCode, codeRef, codeError, banner, submit, pending } = useDevicePairing();
  return (
    <form
      noValidate
      className="flex flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        submit();
      }}
    >
      <p className="text-body">PCの「設定 › スマホから頼む › 端末を追加する」に出るコードを入れてください。</p>
      {banner === undefined ? null : (
        <Banner kind="destructive" title={banner.title} description={banner.description} />
      )}
      <TextField
        ref={codeRef}
        label="コード(6けた)"
        value={code}
        onChange={(event) => {
          changeCode(event.target.value);
        }}
        error={codeError}
        inputMode="numeric"
        autoComplete="one-time-code"
        placeholder="482913"
      />
      <Button type="submit" pending={pending} className="w-full">
        つなぐ
      </Button>
    </form>
  );
}
