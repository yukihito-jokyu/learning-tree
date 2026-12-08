import { useQuery } from "@tanstack/react-query";
import { act, render, waitFor } from "@testing-library/react";
import { expect } from "vitest";
import { Button } from "@learning-tree/ui/components/button";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { requestListQueryOptions } from "../../queries/request";
import { holdSwitchAgent, queryWrapper } from "./queue-fakes";
import { useQueueAgentSwitch } from "./use-queue-agent-switch";

// use-queue-agent-switch.test.tsx で使う、フックを動かす台。bindings と showToast の差し替え（vi.mock）はテストのファイルが置く

export type Switch = ReturnType<typeof useQueueAgentSwitch>;

export const settle = () =>
  new Promise<void>((resolve) => {
    setTimeout(resolve, 0);
  });

export async function renderSwitch(selectedId: string) {
  const latest: { current: Switch | null } = { current: null };
  // フックを呼び、AI の選択肢と送るボタンと、閉じた後の誤りの文だけを置く
  function Switcher({ request }: { request: RequestResponse }) {
    const sw = useQueueAgentSwitch({ request });
    latest.current = sw;
    const {
      dialogOpen,
      options,
      choice,
      choose,
      choiceRef,
      closedError,
      bannerRef,
      saveButtonRef,
      saving,
      unchanged,
      unchangedNoteId,
    } = sw;
    return (
      <div>
        {dialogOpen ? (
          <div>
            {/* 台では、送るときのフォーカスの置き場として探しやすいよう、保存するを先に置く（画面では選択肢の後） */}
            <Button
              ref={saveButtonRef}
              type="submit"
              pending={saving}
              disabled={unchanged}
              aria-describedby={unchanged ? unchangedNoteId : undefined}
            >
              保存する
            </Button>
            {/* 画面の SegmentedControl と同じく、保存の間は選択肢を押せなくする */}
            <fieldset ref={choiceRef} disabled={saving}>
              {options.map((option) => (
                <input
                  key={option.value}
                  type="radio"
                  name="agent"
                  aria-label={option.label}
                  value={option.value}
                  checked={option.value === choice}
                  onChange={() => {
                    choose(option.value);
                  }}
                />
              ))}
            </fieldset>
          </div>
        ) : null}
        {closedError === null ? null : (
          <div ref={bannerRef} tabIndex={-1} aria-label="誤り">
            {closedError.title}
          </div>
        )}
      </div>
    );
  }
  // 画面と同じく一覧を TanStack Query で読む。送った後の読み直し（onSettled）で、選んでいる依頼もそれに替わる
  function Harness() {
    const { data } = useQuery(requestListQueryOptions());
    const selected = data?.find((request) => request.id === selectedId);
    if (selected === undefined) {
      return null;
    }
    return <Switcher request={selected} />;
  }
  render(<Harness />, { wrapper: queryWrapper().wrapper });
  await waitFor(() => {
    expect(latest.current).not.toBeNull();
  });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const step = async (run: (sw: Switch) => void) => {
    await act(async () => {
      run(hook());
      await settle();
      await settle();
    });
  };
  // 保存するボタンにフォーカスを置いて送る
  const resend = async () => {
    document.querySelector<HTMLButtonElement>("button")?.focus();
    await step((sw) => {
      void sw.submit();
    });
  };
  // 開いて AI を選び、保存するボタンにフォーカスを置いて送る
  const save = async (agent: string) => {
    await step((sw) => {
      sw.open();
    });
    await step((sw) => {
      sw.choose(agent);
    });
    await resend();
  };
  // 答えを止めたまま開いて選び、保存するを押す。送っている間にボタンが disabled になったら、ブラウザと同じくフォーカスを
  // 外して body に落とし、それから答え（Error なら失敗）を返す。送っている間にボタンが disabled だったかを返す
  const holdAndSave = async (agent: string, answer: unknown) => {
    const release = holdSwitchAgent(answer);
    await save(agent);
    const button = document.querySelector<HTMLButtonElement>("button");
    const disabledWhileSaving = button?.disabled === true;
    button?.blur();
    await step(release);
    return disabledWhileSaving;
  };
  return { hook, step, save, resend, holdAndSave };
}

// フォーカスの行き先の名前。選択肢と誤りの文は aria-label、ボタンは見える文、どこにも無ければ body
export function focusName(): string {
  const focused = document.activeElement;
  if (focused === null || focused === document.body) {
    return "body";
  }
  return focused.getAttribute("aria-label") ?? focused.textContent;
}
