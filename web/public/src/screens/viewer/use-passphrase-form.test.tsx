import { act, cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { usePassphraseForm } from "./use-passphrase-form";

afterEach(cleanup);

type Form = ReturnType<typeof usePassphraseForm>;

// フックを呼んで、合言葉の欄と主ボタンを置くだけの部品
function renderForm(pending: boolean) {
  const sent: string[] = [];
  const current: { value: Form | undefined } = { value: undefined };
  function Harness() {
    const form = usePassphraseForm({
      pending,
      onSubmit: (passphrase) => {
        sent.push(passphrase);
      },
    });
    current.value = form;
    const { inputRef } = form;
    return (
      <>
        <input ref={inputRef} aria-label="合言葉" />
        <button type="button">見る</button>
      </>
    );
  }
  render(<Harness />);
  const get = () => {
    if (current.value === undefined) {
      throw new Error("フックを呼んでいない");
    }
    return current.value;
  };
  return { sent, get };
}

describe("usePassphraseForm", () => {
  const cases: Array<{ name: string; value: string; pending: boolean; wantSent: string[]; wantCanSubmit: boolean }> = [
    {
      name: "前後の空白を除いて送る",
      value: "  abcdefgh2345\n",
      pending: false,
      wantSent: ["abcdefgh2345"],
      wantCanSubmit: true,
    },
    { name: "空なら送らない", value: "", pending: false, wantSent: [], wantCanSubmit: false },
    { name: "空白だけなら送らない", value: "   ", pending: false, wantSent: [], wantCanSubmit: false },
    { name: "答えを待っている間は送らない", value: "abcdefgh2345", pending: true, wantSent: [], wantCanSubmit: true },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { sent, get } = renderForm(tt.pending);
      act(() => {
        get().changeValue(tt.value);
      });
      act(() => {
        get().submit();
      });
      expect(sent).toStrictEqual(tt.wantSent);
      expect(get().canSubmit).toBe(tt.wantCanSubmit);
      expect(get().value).toBe(tt.value);
    });
  }

  it("主ボタンにフォーカスがあっても、送ったらフォーカスを合言葉の欄へ戻す", () => {
    const { get } = renderForm(false);
    act(() => {
      get().changeValue("abcdefgh2345");
    });
    const button = document.querySelector("button");
    button?.focus();
    expect(document.activeElement).toBe(button);
    act(() => {
      get().submit();
    });
    expect(document.activeElement).toBe(document.querySelector("input"));
  });
});
