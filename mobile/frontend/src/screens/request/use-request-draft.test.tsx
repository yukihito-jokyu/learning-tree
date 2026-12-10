import { act, cleanup } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerCreate, appError, createRequests, resetFakes } from "./request-fakes";
import { closeRequestSent } from "./request-draft";
import { renderForm, rootOptions } from "./request-form-fixtures";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  RequestService: (await import("./request-fakes")).fakeRequestService,
}));

beforeEach(resetFakes);
afterEach(cleanup);

describe("useRequestForm の書きかけ", () => {
  it("画面を離れて戻っても、入れた値と送りかけの client_request_id は残る", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), { requestId: "r1", videoId: "v1", duplicate: true });
    const first = renderForm(rootOptions);
    act(() => {
      first.result.current.changeTitle("固有値");
      first.result.current.changeDescription("行列の固有値");
      first.result.current.changeTemplateId("r1");
      first.result.current.changeAgent("codex");
    });
    await act(async () => {
      await first.result.current.submit();
    });
    first.unmount();
    const { result } = renderForm(rootOptions);
    expect(result.current.title).toBe("固有値");
    expect(result.current.description).toBe("行列の固有値");
    expect(result.current.templateId).toBe("r1");
    expect(result.current.agent).toBe("codex");
    await act(async () => {
      await result.current.submit();
    });
    const [sentFirst, sentSecond] = createRequests;
    expect(sentSecond?.clientRequestId).toBe(sentFirst?.clientRequestId);
  });

  it("送った後に画面を離れて戻っても、送った後の表示を示す", async () => {
    const first = renderForm(rootOptions);
    act(() => {
      first.result.current.changeTitle("固有値");
    });
    await act(async () => {
      await first.result.current.submit();
    });
    first.unmount();
    const { result } = renderForm(rootOptions);
    expect(result.current.sent).toEqual({ title: "固有値", duplicate: false, requestId: "r1" });
  });

  it("送った後の表示が無いときに閉じても（派生を頼む）、入れた値と送りかけは残る", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), { requestId: "r1", videoId: "v1", duplicate: false });
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    act(() => {
      closeRequestSent();
    });
    expect(result.current.title).toBe("固有値");
    await act(async () => {
      await result.current.submit();
    });
    const [first, second] = createRequests;
    expect(second?.clientRequestId).toBe(first?.clientRequestId);
  });
});
