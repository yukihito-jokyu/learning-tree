import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  answerUnpublish,
  appError,
  publication,
  queryWrapper,
  resetFakes,
  shownToasts,
  unpublishedRequests,
} from "./publish-fakes";
import { useUnpublish } from "./use-unpublish";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  PublicationService: (await import("./publish-fakes")).fakePublicationService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./publish-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

function renderUnpublish(target: PublicationResponse) {
  return renderHook(() => useUnpublish({ publication: target }), queryWrapper());
}

async function run(action: () => Promise<void> | void) {
  await act(async () => {
    await action();
  });
}

describe("useUnpublish", () => {
  it.each([
    { state: "unpublished", want: false },
    { state: "preparing", want: true },
    { state: "published", want: true },
    { state: "updating", want: true },
    { state: "stopping", want: false },
    { state: "stopping", stopStalled: true, want: true },
  ])("$state（止まっている: $stopStalled）では公開をやめるを出すか: $want", ({ state, stopStalled = false, want }) => {
    const { result } = renderUnpublish(publication({ state, stopStalled }));
    expect(result.current.canUnpublish).toBe(want);
  });

  it("公開をやめるは確かめを開くだけで送らない", async () => {
    const { result } = renderUnpublish(publication({ state: "published" }));
    await run(() => {
      result.current.ask();
    });
    expect(result.current.asking).toBe(true);
    expect(unpublishedRequests).toEqual([]);
  });

  it("確かめでやめると送らずに閉じる", async () => {
    const { result } = renderUnpublish(publication({ state: "published" }));
    await run(() => {
      result.current.ask();
    });
    await run(() => {
      result.current.cancel();
    });
    expect(result.current.asking).toBe(false);
    expect(unpublishedRequests).toEqual([]);
  });

  it("確かめで公開をやめると、プロジェクトを送り、閉じて、始めたことを知らせる", async () => {
    const { result } = renderUnpublish(publication({ state: "preparing" }));
    await run(() => {
      result.current.ask();
    });
    await run(() => result.current.confirm());
    expect(unpublishedRequests).toEqual([{ projectId: "p1" }]);
    expect(result.current.asking).toBe(false);
    expect(shownToasts).toEqual(["「Go」の公開をやめる処理を始めました"]);
    expect(result.current.banner).toBeNull();
  });

  it("断られたら閉じて、理由を Banner に出す", async () => {
    answerUnpublish(appError("STATE_CONFLICT", "unpublished"));
    const { result } = renderUnpublish(publication({ state: "published" }));
    await run(() => {
      result.current.ask();
    });
    await run(() => result.current.confirm());
    expect(result.current.asking).toBe(false);
    expect(shownToasts).toEqual([]);
    expect(result.current.banner).not.toBeNull();
  });
});
