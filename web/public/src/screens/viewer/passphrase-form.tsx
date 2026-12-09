import { useRef, useState } from "react";
import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { BackToTop } from "./back-to-top";

type PassphraseFormProps = {
  // 入力欄の下に出す文（合言葉が違う・止めている）。空なら出さない
  message: string;
  // 答えを待っている間。主ボタンを押せなくし、回転の印を出す
  pending: boolean;
  // 前後の空白を除いた空でない合言葉を受ける
  onSubmit: (passphrase: string) => void;
};

// 合言葉の入力（設計書「公開ページ（トップ・合言葉・動画とマップ）」の合言葉の入力）。デザインに画面が無いので、
// 晴天の TextField と主ボタンを1枚の箱に置く（作業役の案（人の確認待ち、#89））。空なら送らない（入力検査）。
// 合言葉は PC が作る英小文字と数字なので、貼り付けたときの前後の空白は除いて送る（作業役の案（人の確認待ち、#89））
// 取り次ぎ役が受ける合言葉の上限（relay の schemas/pub.ts）。PC が作る合言葉は12文字
const maxPassphraseLength = 64;

export function PassphraseForm({ message, pending, onSubmit }: PassphraseFormProps) {
  const [value, setValue] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const trimmed = value.trim();
  return (
    <div className="flex flex-col gap-4">
      <BackToTop />
      <form
        className="flex w-full max-w-120 flex-col gap-5 self-center rounded-xl border border-border bg-card p-6"
        onSubmit={(event) => {
          event.preventDefault();
          if (trimmed === "" || pending) {
            return;
          }
          // 主ボタンで送ったときも、押せなくなるボタンにフォーカスを置いたままにせず、欄へ戻す
          input.current?.focus();
          onSubmit(trimmed);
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
          ref={input}
          value={value}
          error={message}
          onChange={(event) => {
            setValue(event.target.value);
          }}
        />
        {/* 誤りの文を読み上げる。送るたびに空に戻すので、同じ文が続いても読み上げる */}
        <output className="sr-only">{message}</output>
        <Button type="submit" disabled={trimmed === ""} pending={pending} className="self-end">
          見る
        </Button>
      </form>
    </div>
  );
}
