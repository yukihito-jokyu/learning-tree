import { act, cleanup, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import type {
  TemplateResponse,
  UpdateTemplateRequest,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { TemplateErrors } from "./template-errors";
import { template } from "./template-fakes";
import type { TemplateField } from "./template-fields";
import type { TemplateEditSave, TemplateSaveOutcome } from "./use-template-edit-save";
import { useTemplateForm } from "./use-template-form";
import type { TemplateContent } from "./use-template-form";

afterEach(cleanup);

const validBody = "{動画の題}と{解説する内容}";
const savedTemplate = template({ id: "t1", name: "解説", body: validBody, state: "saved", revision: 3 });
const maxDescriptionLength = 1000;

// 保存と複製の手書きの差し替え。送った中身を残し、決めた答えを返す
function fakeEditor(options: {
  outcome?: TemplateSaveOutcome;
  field?: TemplateField;
  duplicated?: string | null;
  errors?: TemplateErrors;
}) {
  const saves: Array<{ request: UpdateTemplateRequest; asDraft: boolean }> = [];
  const counts = { clearError: 0, duplicate: 0 };
  const editor: TemplateEditSave = {
    save: (request, asDraft) => {
      saves.push({ request, asDraft });
      return Promise.resolve({ outcome: options.outcome ?? "saved", field: options.field });
    },
    duplicate: () => {
      counts.duplicate += 1;
      return Promise.resolve(options.duplicated ?? null);
    },
    errors: options.errors ?? { banner: null },
    clearError: () => {
      counts.clearError += 1;
    },
    pending: false,
    duplicating: false,
  };
  return { editor, saves, counts };
}

type Setup = {
  template?: TemplateResponse;
  content?: Partial<TemplateContent>;
  dirty?: boolean;
  editor?: ReturnType<typeof fakeEditor>;
};

// 欄の値を持ち、4つの欄（フォーカスの行き先）を置いて、フックの今の答えを外へ出す
function renderForm(setup: Setup = {}) {
  const target = setup.template ?? savedTemplate;
  const fake = setup.editor ?? fakeEditor({});
  const events = { discarded: 0, duplicated: [] as string[] };
  const latest: { current: ReturnType<typeof useTemplateForm> | null } = { current: null };
  function Harness() {
    const [content, setContent] = useState<TemplateContent>({
      name: target.name,
      description: target.description,
      lengthLabel: target.lengthLabel,
      body: target.body,
      ...setup.content,
    });
    latest.current = useTemplateForm({
      template: target,
      kind: "root",
      content,
      dirty: setup.dirty ?? false,
      editor: fake.editor,
      onChange: setContent,
      onDiscard: () => {
        events.discarded += 1;
      },
      onDuplicated: (id) => {
        events.duplicated.push(id);
      },
    });
    const form = latest.current;
    return (
      <>
        <input aria-label="名前" ref={form.nameRef} readOnly value={content.name} />
        <input aria-label="説明" ref={form.descriptionRef} readOnly value={content.description} />
        <input aria-label="長さ" ref={form.lengthLabelRef} readOnly value={content.lengthLabel} />
        <textarea aria-label="指示文" ref={form.bodyRef} readOnly value={content.body} />
      </>
    );
  }
  render(<Harness />);
  const form = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  return { form, fake, events };
}

// 保存の答えを待つ
async function settle() {
  await act(async () => {
    await Promise.resolve();
  });
}

describe("useTemplateForm の保存できるか", () => {
  const cases: Array<{ name: string; setup: Setup; wantCanSave: boolean; wantTone: string }> = [
    { name: "保存済みで変更が無ければ押せない", setup: {}, wantCanSave: false, wantTone: "ok" },
    { name: "保存済みで変更があれば押せる", setup: { dirty: true }, wantCanSave: true, wantTone: "warning" },
    {
      name: "下書きなら変更が無くても押せる",
      setup: { template: { ...savedTemplate, state: "draft" } },
      wantCanSave: true,
      wantTone: "warning",
    },
    {
      name: "必ず入れる項目がそろわなければ押せない",
      setup: { dirty: true, content: { body: "{動画の題}" } },
      wantCanSave: false,
      wantTone: "error",
    },
    {
      name: "差し込めない名前があれば押せない",
      setup: { dirty: true, content: { body: `${validBody}{作者}` } },
      wantCanSave: false,
      wantTone: "error",
    },
    {
      name: "名前が空なら押せない",
      setup: { dirty: true, content: { name: " " } },
      wantCanSave: false,
      wantTone: "error",
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { form } = renderForm(tt.setup);

      expect(form().canSave).toBe(tt.wantCanSave);
      expect(form().status.tone).toBe(tt.wantTone);
    });
  }
});

describe("useTemplateForm の保存", () => {
  const cases: Array<{ name: string; outcome: TemplateSaveOutcome; wantDiscarded: number }> = [
    { name: "保存したら欄を保存した中身に作り直す", outcome: "saved", wantDiscarded: 1 },
    { name: "版が合わなければ欄を読み直した中身に作り直す", outcome: "conflict", wantDiscarded: 1 },
    { name: "失敗したら欄の変更を残す", outcome: "failed", wantDiscarded: 0 },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const editor = fakeEditor({ outcome: tt.outcome });
      const { form, events } = renderForm({ dirty: true, content: { name: "解説2" }, editor });

      act(() => {
        form().submit();
      });
      await settle();

      expect(editor.saves).toEqual([
        {
          request: {
            templateId: "t1",
            name: "解説2",
            description: "",
            lengthLabel: "",
            body: validBody,
            expectedRevision: 3,
          },
          asDraft: false,
        },
      ]);
      expect(events.discarded).toBe(tt.wantDiscarded);
    });
  }

  it("押せないときの送信は何もしない", async () => {
    const editor = fakeEditor({});
    const { form } = renderForm({ editor });

    act(() => {
      form().submit();
    });
    await settle();

    expect(editor.saves).toEqual([]);
  });

  it("下書きの保存は、必ず入れる項目がそろわなくても下書きとして送る", async () => {
    const editor = fakeEditor({ outcome: "draft" });
    const { form, events } = renderForm({
      template: { ...savedTemplate, state: "draft" },
      content: { body: "" },
      editor,
    });

    act(() => {
      form().saveDraft();
    });
    await settle();

    expect(editor.saves.map((s) => s.asDraft)).toEqual([true]);
    expect(events.discarded).toBe(1);
  });

  it("文字数の誤りがあれば送らずに欄の下に出し、誤りを描いてから最初の誤りの欄へ移る", async () => {
    const editor = fakeEditor({});
    const { form } = renderForm({
      dirty: true,
      content: { description: "あ".repeat(maxDescriptionLength + 1) },
      editor,
    });
    // フォーカスが移った時点で描いてある誤り（欄の aria-invalid と誤りの文はこの値から出る）
    let shownAtFocus: string | undefined;
    document.addEventListener(
      "focusin",
      () => {
        shownAtFocus = form().shown.description;
      },
      { once: true },
    );

    act(() => {
      form().submit();
    });
    await settle();

    expect(editor.saves).toEqual([]);
    expect(form().shown.description).toBe("説明が長すぎます。1000文字以下にしてください。");
    expect(editor.counts.clearError).toBe(1);
    expect(document.activeElement).toBe(screen.getByLabelText("説明"));
    expect(shownAtFocus).toBe("説明が長すぎます。1000文字以下にしてください。");
  });
});

describe("useTemplateForm の中核の誤り", () => {
  it("中核の答えの誤りは、その欄の下に出す", () => {
    const editor = fakeEditor({ errors: { body: "指示文が長すぎます。4000文字以下にしてください。", banner: null } });
    const { form } = renderForm({ editor });

    expect(form().shown.body).toBe("指示文が長すぎます。4000文字以下にしてください。");
  });

  it("保存の答えが欄の誤りなら、欄の変更を残してその欄へ移る", async () => {
    const editor = fakeEditor({ outcome: "failed", field: "lengthLabel" });
    const { form, events } = renderForm({ dirty: true, content: { name: "解説2" }, editor });
    screen.getByLabelText("名前").focus();

    act(() => {
      form().submit();
    });
    await settle();

    expect(events.discarded).toBe(0);
    expect(document.activeElement).toBe(screen.getByLabelText("長さ"));
  });
});

describe("useTemplateForm の複製と取り消し", () => {
  const cases: Array<{ name: string; duplicated: string | null; want: string[] }> = [
    { name: "写しができたら写しを選ぶ", duplicated: "copy", want: ["copy"] },
    { name: "写しができなければ選ばない", duplicated: null, want: [] },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { form, events } = renderForm({ editor: fakeEditor({ duplicated: tt.duplicated }) });

      act(() => {
        form().duplicate();
      });
      await settle();

      expect(events.duplicated).toEqual(tt.want);
    });
  }

  it("変更を取り消すと、誤りを消して保存してある中身に戻す", () => {
    const editor = fakeEditor({});
    const { form, events } = renderForm({ dirty: true, editor });

    act(() => {
      form().discard();
    });

    expect(editor.counts.clearError).toBe(1);
    expect(events.discarded).toBe(1);
  });
});

describe("useTemplateForm の差し込む", () => {
  it("指示文の欄をまだ触っていなければ、文の最後に入れて直後へ移る", () => {
    const { form } = renderForm({ content: { body: "はじめ" } });

    act(() => {
      form().insert("動画の題");
    });

    const body = screen.getByLabelText<HTMLTextAreaElement>("指示文");
    expect(form().content.body).toBe("はじめ{動画の題}");
    expect(document.activeElement).toBe(body);
    expect(body.selectionStart).toBe("はじめ{動画の題}".length);
  });

  it("書いている位置を覚えていれば、選んでいる文を置き換えて入れる", () => {
    const { form } = renderForm({ content: { body: "前XX後" } });
    const body = screen.getByLabelText<HTMLTextAreaElement>("指示文");
    body.setSelectionRange("前".length, "前XX".length);

    act(() => {
      form().trackCaret();
    });
    act(() => {
      form().insert("声");
    });

    expect(form().content.body).toBe("前{声}後");
    expect(body.selectionStart).toBe("前{声}".length);
  });
});
