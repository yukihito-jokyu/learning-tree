import { act, renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { addNotice } from "../../notices";
import { useNotices } from "./use-notices";

describe("useNotices", () => {
  const cases: Array<{ name: string; messages: string[]; dismiss: string[]; want: string[] }> = [
    { name: "届いた順に並べる", messages: ["a", "b"], dismiss: [], want: ["a", "b"] },
    { name: "同じ文は1つにまとめる", messages: ["a", "a"], dismiss: [], want: ["a"] },
    { name: "空の文は出さない", messages: [""], dismiss: [], want: [] },
    { name: "閉じた文だけを消す", messages: ["a", "b"], dismiss: ["a"], want: ["b"] },
  ];
  it.each(cases)("$name", ({ messages, dismiss, want }) => {
    const { result } = renderHook(() => useNotices());
    act(() => {
      for (const message of messages) {
        addNotice(message);
      }
    });
    act(() => {
      for (const message of dismiss) {
        result.current.dismiss(message);
      }
    });
    expect(result.current.notices).toEqual(want);
    // 次の場合のために閉じておく
    act(() => {
      for (const message of result.current.notices) {
        result.current.dismiss(message);
      }
    });
  });
});
