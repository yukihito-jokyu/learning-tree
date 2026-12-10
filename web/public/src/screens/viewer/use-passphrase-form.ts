import { useRef, useState } from "react";

export type PassphraseFormOptions = {
  // 答えを待っている間。送らない
  pending: boolean;
  // 前後の空白を除いた空でない合言葉を受ける
  onSubmit: (passphrase: string) => void;
};

// 合言葉の入力の判断。空なら送らない（入力検査）。合言葉は PC が作る英小文字と数字なので、貼り付けたときの前後の空白は除いて送る
// （人が決めた（2026-12-10、PR #267 の質問で答えた））。主ボタンで送ったときも、押せなくなるボタンにフォーカスを置いたままにせず、欄へ戻す
export function usePassphraseForm({ pending, onSubmit }: PassphraseFormOptions) {
  const [value, setValue] = useState("");
  const inputRef = useRef<HTMLInputElement>(null);
  const trimmed = value.trim();
  const submit = () => {
    if (trimmed === "" || pending) {
      return;
    }
    inputRef.current?.focus();
    onSubmit(trimmed);
  };
  return { value, changeValue: setValue, inputRef, canSubmit: trimmed !== "", submit };
}
