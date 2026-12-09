import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerCreate, appError, createRequests, queryWrapper, resetFakes } from "./request-fakes";
import { useRequestForm } from "./use-request-form";
import type { RequestFormOptions } from "./use-request-form";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  RequestService: (await import("./request-fakes")).fakeRequestService,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const project = {
  id: "p1",
  name: "Go標準パッケージ",
  description: "",
  videoCount: 3,
  making: false,
  defaultRootTemplateId: "r2",
  defaultDeriveTemplateId: null,
};
const template = (id: string, kind: string, isDefault = false) => ({
  id,
  kind,
  name: id,
  description: "",
  lengthLabel: "",
  isDefault,
});
const rootOptions: RequestFormOptions = {
  kind: "root",
  project,
  parent: undefined,
  templates: [template("r1", "root", true), template("r2", "root")],
};
const deriveOptions: RequestFormOptions = {
  kind: "derive",
  project,
  parent: { id: "v1", title: "第3回 io", durationMs: 504_000 },
  templates: [template("d1", "derive"), template("d2", "derive", true)],
};

function renderForm(options: RequestFormOptions) {
  return renderHook((props: RequestFormOptions) => useRequestForm(props), {
    wrapper: queryWrapper(),
    initialProps: options,
  });
}

describe("useRequestForm の入力の検査", () => {
  it("題が空なら送らずに題の欄の下に示す", async () => {
    const { result } = renderForm(rootOptions);
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.title).toBe("題を入れてください。");
    expect(createRequests).toEqual([]);
  });

  it("用語が空で時刻の形が違えば、送らずに両方の欄の下に示す", async () => {
    const { result } = renderForm(deriveOptions);
    act(() => {
      result.current.changeTime("5分");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.term).toBe("用語を入れてください。");
    expect(result.current.errors.time).toBe("「分:秒」の形で入れてください(例:05:10)。");
    expect(createRequests).toEqual([]);
  });

  it("時刻が動画の長さ以上なら送らない", async () => {
    const { result } = renderForm(deriveOptions);
    act(() => {
      result.current.changeTerm("io.Copy");
      result.current.changeTime("08:24");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.time).toBe("この動画は 8:24 までです。それより前の時刻を入れてください。");
    expect(createRequests).toEqual([]);
  });

  it("派生で動画を選んでいなければ送らない", async () => {
    const { result } = renderForm({ ...deriveOptions, parent: undefined });
    act(() => {
      result.current.changeTerm("io.Copy");
      result.current.changeTime("05:10");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.parent).toBe("派生を頼む動画を選んでください。");
    expect(createRequests).toEqual([]);
  });
});

describe("useRequestForm の初めの選択", () => {
  it("テンプレートはプロジェクトの既定、無ければ PC の既定を選ぶ", () => {
    expect(renderForm(rootOptions).result.current.templateId).toBe("r2");
    expect(renderForm(deriveOptions).result.current.templateId).toBe("d2");
  });

  it("作成の AI は PC の既定（null で送る）", () => {
    expect(renderForm(rootOptions).result.current.agent).toBe("");
  });
});

describe("useRequestForm の送った結果", () => {
  it("元の動画は題と解説する内容を送り、送った後に送りましたを示す", async () => {
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle(" 固有値 ");
      result.current.changeDescription("2行2列");
      result.current.changeAgent("codex");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(createRequests).toEqual([
      expect.objectContaining({
        kind: "root",
        projectId: "p1",
        templateId: "r2",
        title: " 固有値 ",
        description: "2行2列",
        agent: "codex",
      }),
    ]);
    expect(result.current.sent).toEqual({ title: "固有値" });
  });

  it("派生は動画と用語と時刻（ミリ秒）を送り、AI が PC の既定なら agent を null にする", async () => {
    const { result } = renderForm(deriveOptions);
    act(() => {
      result.current.changeTerm("io.Copy");
      result.current.changeTime("05:10");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(createRequests).toEqual([
      expect.objectContaining({
        kind: "derive",
        projectId: "p1",
        templateId: "d2",
        parentVideoId: "v1",
        cutTimeMs: 310_000,
        term: "io.Copy",
        agent: null,
      }),
    ]);
    expect(result.current.sent).toEqual({ title: "io.Copy" });
  });
});

describe("useRequestForm の client_request_id", () => {
  it("送れたか分からないとき、同じ中身の送り直しは同じ client_request_id を送る", async () => {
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
    expect(result.current.sent).toEqual({ title: "固有値" });
  });

  it("中身を変えて送り直すと、別の client_request_id を送る", async () => {
    answerCreate(appError("RESULT_UNKNOWN"), { requestId: "r2", videoId: "v2", duplicate: false });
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
    const [first, second] = createRequests;
    expect(second?.clientRequestId).not.toBe(first?.clientRequestId);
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

describe("useRequestForm の PC の断り", () => {
  it("PC が欄の誤りで断ったら、その欄の下に示し、入れた値は残す", async () => {
    answerCreate(appError("VIDEO_INVALID_TERM"));
    const { result } = renderForm(deriveOptions);
    act(() => {
      result.current.changeTerm("io.Copy");
      result.current.changeTime("05:10");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.term).toBe("用語が正しくありません。");
    expect(result.current.errors.banner).toBeUndefined();
    expect(result.current.term).toBe("io.Copy");
  });

  it("モデルの誤りは帯に示し、入れた値は残す", async () => {
    answerCreate(appError("REQUEST_INVALID_MODEL"));
    const { result } = renderForm(rootOptions);
    act(() => {
      result.current.changeTitle("固有値");
    });
    await act(async () => {
      await result.current.submit();
    });
    expect(result.current.errors.banner).toEqual({
      title: "PCの設定の既定のモデルが使えません。",
      description: "PCの設定で選び直してください。",
      settings: false,
    });
    expect(result.current.title).toBe("固有値");
  });
});
