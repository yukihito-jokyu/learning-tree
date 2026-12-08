import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { answerConnections, answerSwitchAgent, appError, queryWrapper, queuedRequest, resetFakes } from "./queue-fakes";
import { QueueAgentSwitch } from "./queue-agent-switch";
import { disconnectedNoteText } from "./use-queue-agent-switch";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  RequestService: (await import("./queue-fakes")).fakeRequestService,
  AgentConnectionService: (await import("./queue-fakes")).fakeAgentConnectionService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
}));

// jsdom は dialog の showModal と close を持たないので、開く・閉じるだけをまねる
function showModal(this: HTMLDialogElement) {
  this.setAttribute("open", "");
}

function close(this: HTMLDialogElement) {
  this.removeAttribute("open");
}

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = showModal;
  HTMLDialogElement.prototype.close = close;
});
beforeEach(resetFakes);
afterEach(cleanup);

// aria-describedby の id が指す文を、並んだ順につなぐ
function descriptionOf(element: HTMLElement) {
  return (element.getAttribute("aria-describedby") ?? "")
    .split(" ")
    .filter(Boolean)
    .map((id) => document.querySelector(`[id="${id}"]`)?.textContent ?? "");
}

async function openSwitch() {
  answerConnections([
    { agent: "claude_code", state: "connected", reason: "", models: [] },
    { agent: "codex", state: "disconnected", reason: "", models: [] },
  ]);
  const user = userEvent.setup();
  const { wrapper } = queryWrapper();
  render(<QueueAgentSwitch request={queuedRequest({ id: "w", agent: "claude_code" })} />, { wrapper });
  await user.click(screen.getByRole("button", { name: "AIを変える" }));
  return user;
}

describe("QueueAgentSwitch の作成のAIの欄", () => {
  it("名前「作成のAI」のボタンの並びに2つを置き、名前は AI の名前だけで、つながりの状態は説明として読ませる", async () => {
    await openSwitch();
    expect(await screen.findByRole("radiogroup", { name: "作成のAI" })).toBeTruthy();
    const claude = screen.getByRole<HTMLInputElement>("radio", { name: "Claude Code" });
    const codex = screen.getByRole<HTMLInputElement>("radio", { name: "Codex" });
    expect(claude.checked).toBe(true);
    expect(await screen.findByText("つながっていない")).toBeTruthy();
    expect([descriptionOf(claude), descriptionOf(codex)]).toEqual([["つながっている"], ["つながっていない"]]);
  });

  it("右の矢印で Codex に選び直すと、つながっていない AI を選んだときの注記に変わる", async () => {
    const user = await openSwitch();
    await screen.findByText("つながっていない");
    await user.click(screen.getByRole("radio", { name: "Claude Code" }));
    await user.keyboard("{ArrowRight}");
    expect(screen.getByRole<HTMLInputElement>("radio", { name: "Codex" }).checked).toBe(true);
    expect(screen.getByText(disconnectedNoteText)).toBeTruthy();
  });

  it("開くと選んでいる AI に autofocus が付き、中核が REQUEST_INVALID_AGENT を返すと誤りを出して選んでいる AI へ戻る", async () => {
    const user = await openSwitch();
    await screen.findByText("つながっていない");
    expect(screen.getByRole("radio", { name: "Claude Code" }).hasAttribute("autofocus")).toBe(true);
    answerSwitchAgent(appError("REQUEST_INVALID_AGENT"));
    await user.click(screen.getByRole("radio", { name: "Codex" }));
    await user.click(screen.getByRole("button", { name: "保存する" }));
    expect(await screen.findByText("作成のAIが正しくありません。")).toBeTruthy();
    await waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("radio", { name: "Codex" }));
    });
  });
});
