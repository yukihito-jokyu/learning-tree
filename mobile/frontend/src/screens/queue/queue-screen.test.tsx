import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { routeTree } from "../../routeTree.gen";
import { answerLater, answerNext, appError, queueItems, resetQueueFakes, sentOps, shownToasts } from "./queue-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  RequestService: (await import("./queue-fakes")).fakeRequestService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
  Toast: () => null,
}));

// jsdom は dialog の showModal と close を持たないので、開け閉めの属性とフォーカスの戻りだけをまねたものを置く
// （web/ui の bottom-sheet.test.tsx と同じ）
const openers = new WeakMap<HTMLDialogElement, Element | null>();

function showModal(this: HTMLDialogElement) {
  openers.set(this, document.activeElement);
  this.setAttribute("open", "");
}

function close(this: HTMLDialogElement) {
  this.removeAttribute("open");
  const opener = openers.get(this);
  if (opener instanceof HTMLElement && opener.isConnected && opener !== document.body) {
    opener.focus();
  } else if (document.activeElement instanceof HTMLElement) {
    document.activeElement.blur();
  }
}

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = showModal;
  HTMLDialogElement.prototype.close = close;
});

beforeEach(() => {
  resetQueueFakes();
  queueItems.push(
    {
      id: "w1",
      kind: "derive_create",
      state: "waiting",
      title: "io.Copy",
      queuePosition: 1,
      stage: null,
      startedAt: null,
      errorSummary: null,
    },
    {
      id: "f1",
      kind: "root_create",
      state: "failed",
      title: "第4回",
      queuePosition: 2,
      stage: null,
      startedAt: null,
      errorSummary: "声を作れませんでした",
    },
  );
});
afterEach(cleanup);

// urls の最後を今の住所にし、前のものを戻る先の履歴にする
function renderAt(...urls: string[]) {
  const history = createMemoryHistory({ initialEntries: urls, initialIndex: urls.length - 1 });
  const router = createRouter({ routeTree, history });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return Object.assign(router, { queryClient });
}

// 枠の中のボタンの名前
function sheetButtons() {
  return [...screen.getByRole("dialog").querySelectorAll("button")].map((b) => b.textContent);
}

async function openRow(title: string) {
  fireEvent.click(await screen.findByRole("link", { name: new RegExp(`^${title}`, "u") }));
  return screen.findByRole("dialog");
}

describe("キューの画面の下から出る枠", () => {
  it.each([
    {
      name: "取り消しが STATE_CONFLICT",
      button: "依頼を取り消す",
      code: "STATE_CONFLICT",
      want: "状態が変わりました。",
      op: "cancel w1",
      row: "io.Copy",
    },
    {
      name: "取り消しが REQUEST_NOT_FOUND",
      button: "依頼を取り消す",
      code: "REQUEST_NOT_FOUND",
      want: "依頼が見つかりませんでした。",
      op: "cancel w1",
      row: "io.Copy",
    },
    {
      name: "もう一度試すが REQUEST_NOT_FOUND",
      button: "もう一度試す",
      code: "REQUEST_NOT_FOUND",
      want: "依頼が見つかりませんでした。",
      op: "retry f1",
      row: "第4回",
    },
  ])(
    "$name で断られ、読み直すと行が消えていても、枠を残して帯と「閉じる」だけを示す",
    async ({ button, code, want, op, row }) => {
      answerNext(appError(code), { gone: true });
      renderAt("/queue");
      await openRow(row);
      fireEvent.click(screen.getByRole("button", { name: button }));
      if (button === "依頼を取り消す") {
        fireEvent.click(screen.getByRole("button", { name: "取り消す" }));
      }
      expect(await screen.findByText(want)).toBeTruthy();
      expect(screen.getByRole("dialog")).toBeTruthy();
      expect(sheetButtons()).toEqual(["閉じる"]);
      expect(sentOps).toEqual([op]);
    },
  );

  it("押す前に開いている依頼が一覧から消えたら、枠を残して無くなったことと「閉じる」だけを示し、閉じると戻る", async () => {
    const router = renderAt("/queue");
    await openRow("io.Copy");
    queueItems.splice(0, 1);
    await act(async () => {
      await router.queryClient.invalidateQueries();
    });
    expect(await screen.findByText("この依頼は作成キューの一覧から無くなりました。")).toBeTruthy();
    expect(sheetButtons()).toEqual(["閉じる"]);
    fireEvent.click(screen.getByRole("button", { name: "閉じる" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(router.state.location.search).toEqual({});
    expect(router.history.canGoBack()).toBe(false);
  });

  it("住所から直に開いて戻る先が無ければ、「閉じる」で検索の値を外して置き換える", async () => {
    const router = renderAt("/queue?requestId=w1");
    await screen.findByRole("dialog");
    fireEvent.click(screen.getByRole("button", { name: "閉じる" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(router.state.location.search).toEqual({});
    expect(router.history.canGoBack()).toBe(false);
  });
});

describe("キューの画面の枠の閉じ方", () => {
  it("送っている間に戻ってから取り消せても、もう1回は戻らずキューの画面に残る", async () => {
    const reply = answerLater();
    const router = renderAt("/projects", "/queue");
    await openRow("io.Copy");
    fireEvent.click(screen.getByRole("button", { name: "依頼を取り消す" }));
    fireEvent.click(screen.getByRole("button", { name: "取り消す" }));
    act(() => {
      router.history.back();
    });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    await act(async () => {
      reply();
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(shownToasts).toEqual(["「io.Copy」の依頼を取り消しました"]);
    });
    expect(router.state.location.pathname).toBe("/queue");
  });

  it("「閉じる」を2回続けて押しても、1回だけ戻る", async () => {
    const router = renderAt("/projects", "/queue");
    await openRow("io.Copy");
    const closeButton = screen.getByRole("button", { name: "閉じる" });
    fireEvent.click(closeButton);
    fireEvent.click(closeButton);
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(router.state.location.pathname).toBe("/queue");
  });

  it("行を選ぶと履歴に積み、戻ると枠だけを閉じてキューの画面に残る", async () => {
    const router = renderAt("/queue");
    await openRow("io.Copy");
    expect(router.state.location.search).toEqual({ requestId: "w1" });
    act(() => {
      router.history.back();
    });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(router.state.location.pathname).toBe("/queue");
  });

  it("「閉じる」は戻るで閉じ、枠を開く前の履歴に戻す", async () => {
    const router = renderAt("/queue");
    await openRow("io.Copy");
    fireEvent.click(screen.getByRole("button", { name: "閉じる" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(router.history.canGoBack()).toBe(false);
  });

  it("取り消せて行が消えたら、枠を閉じて画面の題「キュー」へフォーカスを移す", async () => {
    answerNext(null, { gone: true });
    renderAt("/queue");
    await openRow("io.Copy");
    fireEvent.click(screen.getByRole("button", { name: "依頼を取り消す" }));
    fireEvent.click(screen.getByRole("button", { name: "取り消す" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(shownToasts).toEqual(["「io.Copy」の依頼を取り消しました"]);
    expect(document.activeElement).toBe(screen.getByRole("heading", { level: 1, name: "キュー" }));
  });
});

describe("下のタブの「キュー」", () => {
  it("キューの画面を開かなくても、作成キューを読んで失敗した依頼があれば印を付ける", async () => {
    renderAt("/settings");
    expect(await screen.findByText("失敗した依頼あり")).toBeTruthy();
  });
});
