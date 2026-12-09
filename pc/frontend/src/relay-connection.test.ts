import { describe, expect, it } from "vitest";
import { relayConnectionDescription } from "./relay-connection";

describe("relayConnectionDescription", () => {
  it.each([
    {
      name: "つながっていれば、スマホから送れることを示す",
      state: "connected",
      reason: "",
      want: "取り次ぎ役とつながっています。つないだスマホから、このPCに依頼を送れます。",
    },
    { name: "初めてつないでいる間", state: "connecting", reason: "", want: "取り次ぎ役につないでいます。" },
    {
      name: "鍵が合わなければ、配備し直すことを示す",
      state: "disconnected",
      reason: "unauthorized",
      want: "取り次ぎ役の鍵が合いません。配備の命令を実行し直してください。",
    },
    {
      name: "つなぎ直している間も、前の理由を示し続ける",
      state: "connecting",
      reason: "not_deployed",
      want: "取り次ぎ役をまだ配備していません。ターミナルで配備の命令（learning-tree deploy --public-host 公開の住所）を実行してください。",
    },
    {
      name: "知らない理由は、つながっていないことだけを示す",
      state: "disconnected",
      reason: "other",
      want: "取り次ぎ役とつながっていません。",
    },
  ])("$name", ({ state, reason, want }) => {
    expect(relayConnectionDescription({ state, reason })).toBe(want);
  });
});
