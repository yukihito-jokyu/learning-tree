import { describe, expect, it } from "vitest";
import { splitRequestError } from "./request-errors";
import { initialTemplateId, newClientRequestId } from "./request-fields";
import { cutTimeError, cuttable, formatCutTime, formatDuration, parseCutInput } from "./request-time";

function appError(code: string): Error {
  return new Error(code, { cause: { code } });
}

function template(id: string, isDefault: boolean) {
  return { id, kind: "derive", name: id, description: "", lengthLabel: "", isDefault };
}

// 8分24秒と999ミリ秒
const almostEightTwentyFive = 504_999;

describe("parseCutInput", () => {
  const cases: Array<{ name: string; text: string; want: number | null }> = [
    { name: "2けたの分", text: "05:10", want: 310_000 },
    { name: "1けたの分", text: "0:30", want: 30_000 },
    { name: "3けたの分", text: "120:00", want: 7_200_000 },
    { name: "前後の空白は除く", text: " 05:10 ", want: 310_000 },
    { name: "秒が60以上", text: "05:60", want: null },
    { name: "秒が1けた", text: "05:1", want: null },
    { name: "4けたの分", text: "1000:00", want: null },
    { name: "区切りが無い", text: "0510", want: null },
    { name: "空", text: "", want: null },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(parseCutInput(tt.text)).toBe(tt.want);
    });
  }
});

describe("cutTimeError", () => {
  const cases: Array<{ name: string; text: string; durationMs: number; want: string | null }> = [
    { name: "長さより前は通す", text: "05:10", durationMs: 504_000, want: null },
    { name: "0:00 は通す", text: "0:00", durationMs: 504_000, want: null },
    {
      name: "長さちょうどは切り出せない",
      text: "08:24",
      durationMs: 504_000,
      want: "この動画は 8:24 までです。それより前の時刻を入れてください。",
    },
    { name: "形が違う", text: "5分", durationMs: 504_000, want: "「分:秒」の形で入れてください(例:05:10)。" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(cutTimeError(tt.text, tt.durationMs)).toBe(tt.want);
    });
  }
});

describe("formatDuration と cuttable", () => {
  it("長さを分:秒にする", () => {
    expect(formatDuration(almostEightTwentyFive)).toBe("8:24");
  });
  it("切り出す時刻は分も2けたにする", () => {
    expect(formatCutTime(almostEightTwentyFive)).toBe("08:24");
  });
  it("完了で長さのある動画だけを切り出し元にする", () => {
    expect(cuttable({ state: "ready", durationMs: 1000 })).toBe(true);
    expect(cuttable({ state: "making", durationMs: 1000 })).toBe(false);
    expect(cuttable({ state: "ready", durationMs: 0 })).toBe(false);
  });
});

describe("initialTemplateId", () => {
  const project = {
    id: "p",
    name: "p",
    description: "",
    videoCount: 0,
    making: false,
    defaultRootTemplateId: "r1",
    defaultDeriveTemplateId: "d2",
  };
  const cases: Array<{ name: string; ids: Array<[string, boolean]>; kind: "root" | "derive"; want: string }> = [
    {
      name: "プロジェクトの既定",
      ids: [
        ["d1", true],
        ["d2", false],
      ],
      kind: "derive",
      want: "d2",
    },
    {
      name: "プロジェクトの既定が一覧に無ければ、ほかのプロジェクトの既定（isDefault）ではなく先頭",
      ids: [
        ["d1", false],
        ["d3", true],
      ],
      kind: "derive",
      want: "d1",
    },
    {
      name: "どちらも無ければ先頭",
      ids: [
        ["d1", false],
        ["d3", false],
      ],
      kind: "derive",
      want: "d1",
    },
    { name: "一覧が空なら空", ids: [], kind: "root", want: "" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      const templates = tt.ids.map(([id, isDefault]) => template(id, isDefault));
      expect(initialTemplateId(templates, project, tt.kind)).toBe(tt.want);
    });
  }
});

describe("splitRequestError", () => {
  const cases: Array<{ name: string; error: unknown; want: ReturnType<typeof splitRequestError> }> = [
    { name: "誤りが無い", error: null, want: {} },
    {
      name: "用語の誤りは欄の下",
      error: appError("VIDEO_INVALID_TERM"),
      want: { field: "term", fieldText: "用語が正しくありません。" },
    },
    {
      name: "テンプレートが無くなったらテンプレートの欄の下",
      error: appError("TEMPLATE_NOT_FOUND"),
      want: { field: "template", fieldText: "テンプレートが見つかりませんでした。" },
    },
    {
      name: "送れたか分からないときは、送り直しで確かめると示す",
      error: appError("RESULT_UNKNOWN"),
      want: {
        banner: {
          title: "送れたか分かりません。",
          description: "内容を変えずにもう一度送ると、PCに届いたかを確かめます。そのときは同じ依頼が2つ入りません。",
          settings: false,
        },
      },
    },
    {
      name: "PC とつながっていなければ設定を開くを添える",
      error: appError("PC_OFFLINE"),
      want: {
        banner: {
          title: "PCとつながっていません。",
          description: "依頼を送れませんでした。PCでアプリを起動して取り次ぎ役とつながったら、もう一度送ってください。",
          settings: true,
        },
      },
    },
    {
      name: "モデルの誤りは帯に、PC の設定で直すと示す",
      error: appError("REQUEST_INVALID_MODEL"),
      want: {
        banner: {
          title: "PCの設定の既定のモデルが使えません。",
          description: "PCの設定で選び直してください。",
          settings: false,
        },
      },
    },
    {
      name: "AI がつながっていない",
      error: appError("AGENT_OFFLINE"),
      want: {
        banner: {
          title: "選んだAIがPCでつながっていません。",
          description: "PCで作成のAIをつなぐか、ほかのAIを選んでから、もう一度送ってください。",
          settings: false,
        },
      },
    },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(splitRequestError(tt.error)).toEqual(tt.want);
    });
  }
});

describe("newClientRequestId", () => {
  it("UUID の v4 の形で、毎回違う", () => {
    const a = newClientRequestId();
    const b = newClientRequestId();
    expect(a).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u);
    expect(a).not.toBe(b);
  });
});
