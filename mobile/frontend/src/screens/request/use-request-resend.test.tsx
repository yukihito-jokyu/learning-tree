import { act, cleanup } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerCreate, appError, createRequests, resetFakes } from "./request-fakes";
import { renderForm, rootOptions } from "./request-form-fixtures";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  RequestService: (await import("./request-fakes")).fakeRequestService,
}));

beforeEach(resetFakes);
afterEach(cleanup);

describe("useRequestForm の client_request_id", () => {
  it("送れたか分からないとき、同じ中身の送り直しは同じ client_request_id を送り、前の依頼が入っていればふつうに送れたと示す", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), { requestId: "r1", videoId: "v1", duplicate: true });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.banner?.title).toBe("送れたか分かりません。");
    expect(result.current.sent).toBeUndefined();
    await act(async () => {
      await result.current.submit();
    });
    const [first, second] = createRequests;
    expect(first?.clientRequestId).toMatch(/^[0-9a-f-]{36}$/u);
    expect(second?.clientRequestId).toBe(first?.clientRequestId);
    expect(result.current.sent).toEqual({ title: "固有値", duplicate: false, requestId: "r1" });
    act(() => {
      result.current.again();
    });
    expect(result.current.title).toBe("");
  });

  it("送れたか分からない後は、中身を変えても答えが来るまで同じ client_request_id を送る", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), appError("RESULT_UNKNOWN"), {
      requestId: "r2",
      videoId: "v2",
      duplicate: false,
    });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    act(() => {
      result.current.changeTitle("固有ベクトル");
    });
    await act(async () => {
      await result.current.submit();
    });
    await act(async () => {
      await result.current.submit();
    });
    const [first, second, third] = createRequests;
    expect(second?.clientRequestId).toBe(first?.clientRequestId);
    expect(third?.clientRequestId).toBe(first?.clientRequestId);
    expect(result.current.sent).toEqual({ title: "固有ベクトル", duplicate: false, requestId: "r2" });
  });

  it("中身を直して送り直し、前の依頼が PC に入っていたら、直した中身はまだ送っていないと示し、入れた値は残す", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), { requestId: "r1", videoId: "v1", duplicate: true });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    act(() => {
      result.current.changeTitle("固有ベクトル");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.sent).toEqual({ title: "固有ベクトル", duplicate: true, requestId: "r1" });
    act(() => {
      result.current.again();
    });
    expect(result.current.sent).toBeUndefined();
    expect(result.current.title).toBe("固有ベクトル");
  });

  it("続けて頼むと、送った後の表示を閉じて欄を空け、次は別の client_request_id を送る", async () => {
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    act(() => {
      result.current.again();
    });
    expect(result.current.sent).toBeUndefined();
    expect(result.current.title).toBe("");
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    const [first, second] = createRequests;
    expect(second?.clientRequestId).not.toBe(first?.clientRequestId);
  });
});

describe("useRequestForm の断りと答えが無いとき", () => {
  it("PC が断ったら、次に送るときは別の client_request_id を送る", async () => {
    answerCreate(appError("AGENT_OFFLINE"), { requestId: "r1", videoId: "v1", duplicate: false });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    await act(async () => {
      await result.current.submit();
    });
    const [first, second] = createRequests;
    expect(second?.clientRequestId).not.toBe(first?.clientRequestId);
  });

  it("取り次ぎ役が答えないときは、同じ client_request_id で送り直す", async () => {
    answerCreate(appError("RELAY_UNAVAILABLE"), { requestId: "r1", videoId: "v1", duplicate: false });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    await act(async () => {
      await result.current.submit();
    });
    const [first, second] = createRequests;
    expect(second?.clientRequestId).toBe(first?.clientRequestId);
  });

  it("送れたか分からない後に PC とつながっていないと断られても、次は同じ client_request_id を送る", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), appError("PC_OFFLINE"), {
      requestId: "r1",
      videoId: "v1",
      duplicate: true,
    });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    await act(async () => {
      await result.current.submit();
    });
    await act(async () => {
      await result.current.submit();
    });
    const [first, second, third] = createRequests;
    expect(second?.clientRequestId).toBe(first?.clientRequestId);
    expect(third?.clientRequestId).toBe(first?.clientRequestId);
  });
});
