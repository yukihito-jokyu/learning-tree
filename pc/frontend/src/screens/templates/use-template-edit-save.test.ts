import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { templateKeys } from "../../queries/template";
import { answer, appError, queryWrapper, resetFakes, serviceCalls, shownToasts, template } from "./template-fakes";
import type { TemplateSaveResult } from "./use-template-edit-save";
import { useTemplateEditSave } from "./use-template-edit-save";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  TemplateService: (await import("./template-fakes")).fakeTemplateService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./template-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);

const request = { templateId: "t1", name: " 解説 ", description: "", lengthLabel: "", body: "", expectedRevision: 3 };

function renderSave(selectedId: string | undefined = "t1") {
  const { wrapper, queryClient } = queryWrapper();
  const view = renderHook((id: string | undefined) => useTemplateEditSave(id), { wrapper, initialProps: selectedId });
  return { ...view, queryClient };
}

describe("useTemplateEditSave の保存", () => {
  const cases: Array<{
    name: string;
    asDraft: boolean;
    answer: unknown;
    wantOp: string;
    want: TemplateSaveResult;
    wantToasts: string[];
    wantErrors: object;
  }> = [
    {
      name: "下書きのまま保存したら draft を返し、下書きを保存したと知らせる",
      asDraft: true,
      answer: { templateId: "t1", revision: 4, state: "draft" },
      wantOp: "UpdateDraft",
      want: { outcome: "draft", field: undefined },
      wantToasts: ["下書きを保存しました"],
      wantErrors: { banner: null },
    },
    {
      name: "検査して保存したら saved を返し、前後の空白を除いた名前で知らせる",
      asDraft: false,
      answer: { templateId: "t1", revision: 4, state: "saved" },
      wantOp: "Update",
      want: { outcome: "saved", field: undefined },
      wantToasts: ["「解説」を保存しました"],
      wantErrors: { banner: null },
    },
    {
      name: "答えが無ければ failed を返し、知らせない",
      asDraft: false,
      answer: null,
      wantOp: "Update",
      want: { outcome: "failed", field: undefined },
      wantToasts: [],
      wantErrors: { banner: null },
    },
    {
      name: "版が合わなければ conflict を返し、誤りを Banner に出す",
      asDraft: false,
      answer: appError("REVISION_CONFLICT"),
      wantOp: "Update",
      want: { outcome: "conflict", field: undefined },
      wantToasts: [],
      wantErrors: {
        banner: {
          title: "別の画面で変わりました。",
          description: "新しい内容を読み直しました。確かめてから、もう一度保存してください。",
        },
      },
    },
    {
      name: "名前の誤りは failed と名前の欄を返し、名前の欄の下に出す",
      asDraft: true,
      answer: appError("TEMPLATE_INVALID_NAME"),
      wantOp: "UpdateDraft",
      want: { outcome: "failed", field: "name" },
      wantToasts: [],
      wantErrors: {
        name: "名前が正しくありません。前後の空白を除いて、1文字以上100文字以下で入れてください。",
        banner: null,
      },
    },
    {
      name: "足りない項目の誤りは指示文の欄を返し、名前を添えて指示文の欄の下に出す",
      asDraft: false,
      answer: appError("MISSING_PLACEHOLDER", ["動画の題", "解説する内容"]),
      wantOp: "Update",
      want: { outcome: "failed", field: "body" },
      wantToasts: [],
      wantErrors: {
        body: "必ず入れる項目が足りません。{動画の題}・{解説する内容}。「差し込む」で入れてください。",
        banner: null,
      },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answer(tt.wantOp === "Update" ? "Update" : "UpdateDraft", tt.answer);
      const { result } = renderSave();

      let got: TemplateSaveResult | null = null;
      // 返した時点の誤り。呼び手はすぐに誤りの欄へ移るので、返す前に描いてあること
      let errorsAtReturn: unknown = null;
      await act(async () => {
        got = await result.current.save(request, tt.asDraft);
        errorsAtReturn = result.current.errors;
      });

      expect(got).toEqual(tt.want);
      expect(errorsAtReturn).toEqual(tt.wantErrors);
      expect(serviceCalls).toEqual([{ op: tt.wantOp, request }]);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(result.current.errors).toEqual(tt.wantErrors);
    });
  }
});

describe("useTemplateEditSave の誤りを消す時", () => {
  it("選んでいるテンプレートが変わったら誤りを消し、同じままなら残す", async () => {
    answer("Update", appError("REVISION_CONFLICT"));
    const { result, rerender } = renderSave("t1");
    await act(async () => {
      await result.current.save(request, false);
    });

    rerender("t1");
    expect(result.current.errors.banner).not.toBeNull();

    rerender("t2");
    expect(result.current.errors.banner).toBeNull();
  });

  it("次の保存を始めたら前の誤りを消す", async () => {
    answer("Update", appError("REVISION_CONFLICT"));
    const { result } = renderSave();
    await act(async () => {
      await result.current.save(request, false);
    });

    answer("Update", { templateId: "t1", revision: 5, state: "saved" });
    await act(async () => {
      await result.current.save(request, false);
    });

    expect(result.current.errors.banner).toBeNull();
  });
});

describe("useTemplateEditSave の複製", () => {
  const cases: Array<{
    name: string;
    answer: unknown;
    // 答えの後に一覧にある写しの名前。undefined なら一覧に無い
    listedName?: string;
    want: string | null;
    wantToasts: string[];
    wantBanner: boolean;
  }> = [
    {
      name: "写しを作ったら、一覧から引いた写しの名前で知らせて ID を返す",
      answer: { templateId: "copy", revision: 1, state: "draft" },
      listedName: "解説 のコピー",
      want: "copy",
      wantToasts: ["「解説 のコピー」を作りました"],
      wantBanner: false,
    },
    {
      name: "一覧に写しが無ければ、複製したと知らせる",
      answer: { templateId: "copy", revision: 1, state: "draft" },
      want: "copy",
      wantToasts: ["複製しました"],
      wantBanner: false,
    },
    {
      name: "答えが無ければ null を返す",
      answer: null,
      want: null,
      wantToasts: [],
      wantBanner: false,
    },
    {
      name: "失敗したら null を返し、誤りを Banner に出す",
      answer: appError("TEMPLATE_NOT_FOUND"),
      want: null,
      wantToasts: [],
      wantBanner: true,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answer("Duplicate", tt.answer);
      const { result, queryClient } = renderSave();
      if (tt.listedName !== undefined) {
        queryClient.setQueryData(templateKeys.list(), [template({ id: "copy", name: tt.listedName })]);
      }

      let got: string | null = "unset";
      await act(async () => {
        got = await result.current.duplicate("t1");
      });

      expect(got).toBe(tt.want);
      expect(serviceCalls).toEqual([{ op: "Duplicate", request: { templateId: "t1" } }]);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(result.current.errors.banner !== null).toBe(tt.wantBanner);
    });
  }
});
