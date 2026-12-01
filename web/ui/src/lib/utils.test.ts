import { describe, expect, it } from "vitest";
import { cn } from "@learning-tree/ui/lib/utils";

describe("cn", () => {
  it.each([
    {
      name: "文字の段と色を重ねると両方残る",
      inputs: ["text-label", "text-destructive"],
      want: "text-label text-destructive",
    },
    {
      name: "色と文字の段の順でも両方残る",
      inputs: ["text-foreground", "text-body"],
      want: "text-foreground text-body",
    },
    { name: "文字の段どうしは後ろが勝つ", inputs: ["text-label", "text-body"], want: "text-body" },
    { name: "色どうしは後ろが勝つ", inputs: ["text-foreground", "text-destructive"], want: "text-destructive" },
    {
      name: "晴天の影と影の色を重ねると両方残る",
      inputs: ["shadow-press", "shadow-destructive"],
      want: "shadow-press shadow-destructive",
    },
    { name: "晴天の影どうしは後ろが勝つ", inputs: ["shadow-press", "shadow-none"], want: "shadow-none" },
    { name: "晴天の動きどうしは後ろが勝つ", inputs: ["ease-standard", "ease-exit"], want: "ease-exit" },
    {
      name: "晴天の動きと動きの長さを重ねると両方残る",
      inputs: ["ease-standard", "duration-120"],
      want: "ease-standard duration-120",
    },
    { name: "条件の付いたクラスを外す", inputs: ["bg-muted", false, undefined], want: "bg-muted" },
  ])("$name", ({ inputs, want }) => {
    expect(cn(...inputs)).toBe(want);
  });
});
