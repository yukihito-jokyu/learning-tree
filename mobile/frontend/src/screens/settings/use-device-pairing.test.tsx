import { act, cleanup, fireEvent, render, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerPair, appError, pairRequests, queryWrapper, resetFakes, shownToasts } from "./settings-fakes";
import { clearDeviceRejected, markDeviceRejected, useDeviceRejected } from "../../device-rejected";
import { isPairingCode, useDevicePairing } from "./use-device-pairing";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  DeviceService: (await import("./settings-fakes")).fakeDeviceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(() => {
  resetFakes();
  clearDeviceRejected();
});
afterEach(cleanup);

function renderPairing() {
  const { wrapper } = queryWrapper();
  return renderHook(() => useDevicePairing(), { wrapper });
}

describe("isPairingCode", () => {
  const cases: Array<{ name: string; value: string; want: boolean }> = [
    { name: "6けたの数字", value: "482913", want: true },
    { name: "前後と間の空白は除く", value: " 482 913 ", want: true },
    { name: "5けた", value: "48291", want: false },
    { name: "7けた", value: "4829130", want: false },
    { name: "英字を含む", value: "48a913", want: false },
    { name: "全角の数字", value: "４８２９１３", want: false },
    { name: "空", value: "", want: false },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(isPairingCode(tt.value)).toBe(tt.want);
    });
  }
});

describe("useDevicePairing の入力の検査", () => {
  const cases: Array<{ name: string; value: string }> = [
    { name: "5けたは送らずに欄の下に示す", value: "48291" },
    { name: "7けたは送らずに欄の下に示す", value: "4829130" },
    { name: "英字を含む値は送らずに欄の下に示す", value: "48a913" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      const { result } = renderPairing();
      act(() => {
        result.current.changeCode(tt.value);
      });
      expect(result.current.codeError).toBeUndefined();
      act(() => {
        result.current.submit();
      });
      expect(result.current.codeError).toBe("6けたの数字を入れてください。");
      expect(result.current.banner).toBeUndefined();
      expect(pairRequests).toEqual([]);
    });
  }

  it("押した後は、入れ直すたびに示し直す", () => {
    const { result } = renderPairing();
    act(() => {
      result.current.submit();
    });
    expect(result.current.codeError).toBe("6けたの数字を入れてください。");
    act(() => {
      result.current.changeCode("482913");
    });
    expect(result.current.codeError).toBeUndefined();
    act(() => {
      result.current.changeCode("4829");
    });
    expect(result.current.codeError).toBe("6けたの数字を入れてください。");
  });
});

describe("useDevicePairing の送った結果", () => {
  it("断られた後につなぎ直したら、断られた理由の帯を消す", async () => {
    markDeviceRejected();
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => ({ pairing: useDevicePairing(), rejected: useDeviceRejected() }), { wrapper });
    expect(result.current.rejected).toBe(true);
    act(() => {
      result.current.pairing.changeCode("482913");
    });
    act(() => {
      result.current.pairing.submit();
    });
    await waitFor(() => {
      expect(result.current.rejected).toBe(false);
    });
  });

  it("つなげなかったら、断られた理由の帯を残す", async () => {
    markDeviceRejected();
    answerPair(appError("CODE_INVALID"));
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => ({ pairing: useDevicePairing(), rejected: useDeviceRejected() }), { wrapper });
    act(() => {
      result.current.pairing.changeCode("482913");
    });
    act(() => {
      result.current.pairing.submit();
    });
    await waitFor(() => {
      expect(result.current.pairing.codeError).toBe("コードが違うか期限が切れています。");
    });
    expect(result.current.rejected).toBe(true);
  });

  it("つなげたら中核に入れた値を送り、欄を空けて知らせる", async () => {
    const { result } = renderPairing();
    act(() => {
      result.current.changeCode(" 482 913 ");
    });
    act(() => {
      result.current.submit();
    });
    await waitFor(() => {
      expect(shownToasts).toEqual(["PCとつながりました"]);
    });
    expect(pairRequests).toEqual([{ code: " 482 913 " }]);
    expect(result.current.code).toBe("");
    expect(result.current.codeError).toBeUndefined();
    expect(result.current.banner).toBeUndefined();
  });

  const failures: Array<{ name: string; code: string; wantField?: string; wantBanner?: string }> = [
    {
      name: "コードが違うか期限切れは欄の下に示す",
      code: "CODE_INVALID",
      wantField: "コードが違うか期限が切れています。",
    },
    {
      name: "中核がコードの形を断ったら欄の下に示す",
      code: "DEVICE_INVALID_CODE",
      wantField: "6けたの数字を入れてください。",
    },
    { name: "5台つないであればフォームの上に示す", code: "DEVICE_LIMIT", wantBanner: "つなげるスマホは5台までです。" },
    {
      name: "取り次ぎ役が答えなければフォームの上に示す",
      code: "RELAY_UNAVAILABLE",
      wantBanner: "取り次ぎ役が答えません。",
    },
    {
      name: "取り次ぎ役が形を断ったらフォームの上に示す",
      code: "INVALID_INPUT",
      wantBanner: "このアプリの版では、PCとつなげません。",
    },
    { name: "表にないコードは既定の文をフォームの上に示す", code: "INTERNAL", wantBanner: "うまくいきませんでした。" },
  ];
  for (const tt of failures) {
    it(tt.name, async () => {
      answerPair(appError(tt.code));
      const { result } = renderPairing();
      act(() => {
        result.current.changeCode("482913");
      });
      act(() => {
        result.current.submit();
      });
      await waitFor(() => {
        expect(result.current.pending).toBe(false);
        expect(pairRequests).toHaveLength(1);
      });
      await waitFor(() => {
        expect(result.current.codeError ?? result.current.banner).toBeDefined();
      });
      expect(result.current.codeError).toBe(tt.wantField);
      expect(result.current.banner?.title).toBe(tt.wantBanner);
      expect(shownToasts).toEqual([]);
      expect(result.current.code).toBe("482913");
    });
  }

  it("断られた後に入れ直すと、断られた文を消す", async () => {
    answerPair(appError("CODE_INVALID"));
    const { result } = renderPairing();
    act(() => {
      result.current.changeCode("482913");
    });
    act(() => {
      result.current.submit();
    });
    await waitFor(() => {
      expect(result.current.codeError).toBe("コードが違うか期限が切れています。");
    });
    act(() => {
      result.current.changeCode("48291");
    });
    expect(result.current.codeError).toBeUndefined();
  });
});

// フックを呼んで欄を置くだけの部品。フォーカスの行き先を確かめる
function Probe() {
  const { code, changeCode, codeRef, codeError, submit } = useDevicePairing();
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        submit();
      }}
    >
      <input
        ref={codeRef}
        aria-label="コード"
        aria-invalid={codeError === undefined ? undefined : true}
        value={code}
        onChange={(event) => {
          changeCode(event.target.value);
        }}
      />
      <button type="submit">つなぐ</button>
    </form>
  );
}

describe("useDevicePairing のフォーカス", () => {
  it("形が違えば、誤りを描いてから欄へ移る", () => {
    const { wrapper } = queryWrapper();
    const view = render(<Probe />, { wrapper });
    const button = view.getByRole("button", { name: "つなぐ" });
    button.focus();
    act(() => {
      button.click();
    });
    const input = view.getByLabelText("コード");
    expect(document.activeElement).toBe(input);
    expect(input.getAttribute("aria-invalid")).toBe("true");
    expect(pairRequests).toEqual([]);
  });

  it("取り次ぎ役に断られたら、誤りを描いてから欄へ移る", async () => {
    answerPair(appError("CODE_INVALID"));
    const { wrapper } = queryWrapper();
    const view = render(<Probe />, { wrapper });
    const input = view.getByLabelText("コード");
    act(() => {
      input.focus();
    });
    fireEvent.change(input, { target: { value: "482913" } });
    const button = view.getByRole("button", { name: "つなぐ" });
    act(() => {
      button.focus();
      button.click();
    });
    await waitFor(() => {
      expect(input.getAttribute("aria-invalid")).toBe("true");
    });
    expect(document.activeElement).toBe(input);
    expect(pairRequests).toEqual([{ code: "482913" }]);
  });
});
