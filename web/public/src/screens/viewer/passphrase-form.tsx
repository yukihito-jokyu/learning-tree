import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { BackToTop } from "./back-to-top";
import type { PassphraseFormOptions } from "./use-passphrase-form";
import { usePassphraseForm } from "./use-passphrase-form";

type PassphraseFormProps = PassphraseFormOptions & {
  // 入力欄の下に出す文（合言葉が違う・止めている）。空なら出さない
  message: string;
};

// 合言葉の入力（設計書「公開ページ（トップ・合言葉・動画とマップ）」の合言葉の入力）。デザインに画面が無いので、
// 晴天の TextField と主ボタンを1枚の箱に置く（人が決めた（2026-12-10、PR #267 の質問で答えた））。判断は use-passphrase-form.ts にあり、ここは見せるだけ。
// 取り次ぎ役が受ける合言葉の上限（relay の schemas/pub.ts）。PC が作る合言葉は12文字
const maxPassphraseLength = 64;

export function PassphraseForm({ message, pending, onSubmit }: PassphraseFormProps) {
  const { value, changeValue, inputRef, canSubmit, submit } = usePassphraseForm({ pending, onSubmit });
  return (
    <div className="flex flex-col gap-4">
      <BackToTop />
      <form
        className="flex w-full max-w-120 flex-col gap-5 self-center rounded-xl border border-border bg-card p-6"
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        <div className="flex flex-col gap-1">
          <h1 className="text-heading">合言葉を入れてください</h1>
          <p className="text-label text-muted-foreground">このプロジェクトは、合言葉を知っている人だけが見られます。</p>
        </div>
        <TextField
          label="合言葉"
          name="passphrase"
          autoComplete="off"
          maxLength={maxPassphraseLength}
          autoCapitalize="none"
          spellCheck={false}
          ref={inputRef}
          value={value}
          error={message}
          onChange={(event) => {
            changeValue(event.target.value);
          }}
        />
        {/* 誤りの文を読み上げる。送るたびに空に戻すので、同じ文が続いても読み上げる */}
        <output className="sr-only">{message}</output>
        <Button type="submit" disabled={!canSubmit} pending={pending} className="self-end">
          見る
        </Button>
      </form>
    </div>
  );
}
