import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  answer,
  appError,
  queryWrapper,
  recordFocus,
  resetFakes,
  serviceCalls,
  shownToasts,
  template,
} from "./template-fakes";
import { useTemplateCreate } from "./use-template-create";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  TemplateService: (await import("./template-fakes")).fakeTemplateService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./template-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

type Create = ReturnType<typeof useTemplateCreate>;
type Props = { templates: readonly TemplateResponse[]; editedNames?: ReadonlyMap<string, string> };

// フックの今の答えを外へ出し、名前の欄（フォーカスの行き先）と、欄に結んだ誤りの文だけを置く
function renderCreate(props: Props) {
  const created: string[] = [];
  // 作り終えたときに受け取った種類。テンプレートの画面は、この種類を住所に入れる
  const createdKinds: string[] = [];
  const latest: { current: Create | null } = { current: null };
  function Harness({ templates, editedNames }: Props) {
    latest.current = useTemplateCreate({
      initialKind: "root",
      templates,
      editedNames: editedNames ?? new Map(),
      onCreated: (id, kind) => {
        created.push(id);
        createdKinds.push(kind);
      },
    });
    const { nameRef, nameError } = latest.current;
    return (
      <>
        <button type="button">ほかの所</button>
        <input
          aria-label="名前"
          ref={nameRef}
          aria-invalid={nameError === undefined ? undefined : true}
          aria-describedby={nameError === undefined ? undefined : "name-error"}
        />
        {nameError === undefined ? null : <p id="name-error">{nameError}</p>}
      </>
    );
  }
  const { wrapper } = queryWrapper();
  const view = render(<Harness {...props} />, { wrapper });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const submit = async (name: string) => {
    act(() => {
      hook().changeName(name);
    });
    await act(async () => {
      await hook().submit();
    });
  };
  return {
    hook,
    submit,
    created,
    createdKinds,
    rerender: (next: Props) => {
      view.rerender(<Harness {...next} />);
    },
  };
}

const saveDraft = (templateId: string, revision: number) => ({
  op: "UpdateDraft",
  // 送る名前は入力のまま（前後の空白を除くのは中核）
  request: { templateId, name: " 解説 ", description: "", lengthLabel: "", body: "", expectedRevision: revision },
});
// 下書きの版。一覧の値を送ることを確かめるため、作った下書きの版（1）と違う値にする
const firstDraftRevision = 4;
const secondDraftRevision = 3;
const createRoot = { op: "Create", request: { kind: "root" } };

describe("useTemplateCreate の作って名前を入れる", () => {
  const cases: Array<{
    name: string;
    templates: TemplateResponse[];
    editedNames?: Map<string, string>;
    wantCalls: unknown[];
    wantId: string;
  }> = [
    {
      name: "名前の無い下書きが無ければ、下書きを作ってから名前を入れる",
      templates: [template({ id: "saved", name: "保存済み", state: "saved" })],
      wantCalls: [createRoot, saveDraft("new", 1)],
      wantId: "new",
    },
    {
      name: "同じ種類の名前の無い下書きがあれば、作らずに一覧で最初の下書きへその版で名前を入れる",
      templates: [
        template({ id: "d1", revision: firstDraftRevision }),
        template({ id: "d2", revision: secondDraftRevision }),
      ],
      wantCalls: [saveDraft("d1", firstDraftRevision)],
      wantId: "d1",
    },
    {
      name: "種類の違う名前の無い下書きは使わない",
      templates: [template({ id: "d1", kind: "derive" })],
      wantCalls: [createRoot, saveDraft("new", 1)],
      wantId: "new",
    },
    {
      name: "名前の入った下書きは使わない",
      templates: [template({ id: "d1", name: "書きかけ" })],
      wantCalls: [createRoot, saveDraft("new", 1)],
      wantId: "new",
    },
    {
      name: "保存していない変更がある下書きは飛ばし、次の下書きを使う",
      templates: [template({ id: "d1" }), template({ id: "d2", revision: secondDraftRevision })],
      editedNames: new Map([["d1", "書いている途中"]]),
      wantCalls: [saveDraft("d2", secondDraftRevision)],
      wantId: "d2",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answer("Create", { templateId: "new", revision: 1, state: "draft" });
      answer("UpdateDraft", { templateId: tt.wantId, revision: 9, state: "draft" });
      const { submit, created } = renderCreate({ templates: tt.templates, editedNames: tt.editedNames });

      await submit(" 解説 ");

      expect(serviceCalls).toEqual(tt.wantCalls);
      expect(created).toEqual([tt.wantId]);
      expect(shownToasts).toEqual(["「解説」を作りました。指示文を書いて保存してください。"]);
    });
  }

  it("選び直した種類で下書きを作り、作り終えたらその種類を知らせる", async () => {
    answer("Create", { templateId: "new", revision: 1, state: "draft" });
    answer("UpdateDraft", { templateId: "new", revision: 2, state: "draft" });
    const { hook, submit, created, createdKinds } = renderCreate({ templates: [template({ id: "d1" })] });

    act(() => {
      hook().changeKind("derive");
    });
    await submit(" 解説 ");

    expect(serviceCalls).toEqual([{ op: "Create", request: { kind: "derive" } }, saveDraft("new", 1)]);
    expect(created).toEqual(["new"]);
    expect(createdKinds).toEqual(["derive"]);
  });

  it("種類でない値は選ばない", () => {
    const { hook } = renderCreate({ templates: [] });

    act(() => {
      hook().changeKind("other");
    });

    expect(hook().kind).toBe("root");
  });
});

describe("useTemplateCreate の名前の確かめとフォーカス", () => {
  it("開いたときに名前の欄へ移るよう、名前の欄に autofocus を付ける（移すのは dialog の showModal）", () => {
    renderCreate({ templates: [] });

    expect(screen.getByLabelText<HTMLInputElement>("名前").autofocus).toBe(true);
  });

  it("名前が空なら送らずに欄の下に誤りを出し、誤りを結んでから名前の欄へ戻る。直すと誤りが消える", async () => {
    const { hook, submit } = renderCreate({ templates: [] });
    screen.getByRole("button", { name: "ほかの所" }).focus();
    const marks = recordFocus();

    await submit("  ");

    const want = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";
    expect(serviceCalls).toEqual([]);
    expect(hook().nameError).toBe(want);
    expect(document.activeElement).toBe(screen.getByLabelText("名前"));
    expect(marks.at(-1)).toEqual({ label: "名前", invalid: "true", description: want });

    act(() => {
      hook().changeName("解説");
    });
    expect(hook().nameError).toBeUndefined();
  });

  it("名前を入れる前は、空でも誤りを出さない", () => {
    const { hook } = renderCreate({ templates: [] });

    expect(hook().nameError).toBeUndefined();
  });
});

describe("useTemplateCreate の失敗", () => {
  it("下書きを作れなければ、名前を入れずに誤りを Banner に出す", async () => {
    answer("Create", appError("INTERNAL"));
    const { hook, submit, created } = renderCreate({ templates: [] });

    await submit("解説");

    expect(serviceCalls.map((c) => c.op)).toEqual(["Create"]);
    expect(hook().banner).toEqual({ title: "読み込めませんでした。", description: "アプリを起動し直してください。" });
    expect(created).toEqual([]);
    expect(shownToasts).toEqual([]);
  });

  it("名前を入れるのが落ちたら、名前の誤りを欄の下に出し、誤りを結んでから欄へ戻り、次は作った下書きを使い直す", async () => {
    answer("Create", { templateId: "new", revision: 1, state: "draft" });
    answer("UpdateDraft", appError("TEMPLATE_INVALID_NAME"));
    const { hook, submit, created, rerender } = renderCreate({ templates: [] });
    screen.getByRole("button", { name: "ほかの所" }).focus();
    const marks = recordFocus();

    await submit("解説");

    const want = "名前が正しくありません。前後の空白を除いて、1文字以上100文字以下で入れてください。";
    expect(hook().nameError).toBe(want);
    expect(hook().banner).toBeNull();
    expect(document.activeElement).toBe(screen.getByLabelText("名前"));
    expect(marks.at(-1)).toEqual({ label: "名前", invalid: "true", description: want });
    expect(created).toEqual([]);

    // 作った下書きは、一覧の読み直しで名前の無い下書きとして戻ってくる
    rerender({ templates: [template({ id: "new", revision: 1 })] });
    answer("UpdateDraft", { templateId: "new", revision: 2, state: "draft" });
    serviceCalls.length = 0;

    await submit(" 解説 ");

    expect(serviceCalls).toEqual([saveDraft("new", 1)]);
    expect(created).toEqual(["new"]);
    expect(hook().nameError).toBeUndefined();
  });
});
