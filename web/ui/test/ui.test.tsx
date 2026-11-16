// @vitest-environment jsdom
import fs from "node:fs";
import path from "node:path";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { applyTheme, StatusLabel } from "../src";

const tokens = JSON.parse(fs.readFileSync(path.join(import.meta.dirname, "..", "tokens.json"), "utf8"));
const css = fs.readFileSync(path.join(import.meta.dirname, "..", "src", "tokens.css"), "utf8");

describe("tokens.css", () => {
  it("tokens.json の全ての色を明と暗で持つ", () => {
    for (const t of tokens.color.tokens) {
      expect(css).toContain(`--${t.name}: ${t.value.light};`);
      expect(css).toContain(`--${t.name}: ${t.value.dark};`);
    }
  });
});

describe("applyTheme", () => {
  it("system は属性を外し、light と dark は属性に入れる", () => {
    const el = document.createElement("html");
    applyTheme("dark", el);
    expect(el.getAttribute("data-theme")).toBe("dark");
    applyTheme("system", el);
    expect(el.hasAttribute("data-theme")).toBe(false);
  });
});

describe("StatusLabel", () => {
  it("色だけでなく文言を出す", () => {
    render(<StatusLabel status="failed" />);
    expect(screen.getByText("失敗")).toBeTruthy();
  });
});
