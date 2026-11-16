import { describe, expect, it } from "vitest";
import { say } from "../src/messages";

describe("失敗の文", () => {
  it("知っている理由は文にし、知らない理由は理由の名前を添える", () => {
    expect(say("PC_OFFLINE")).toBe("PC が動いていないか、つながっていません。");
    expect(say("HTTP_502")).toBe("うまくいきませんでした（HTTP_502）");
  });
});
