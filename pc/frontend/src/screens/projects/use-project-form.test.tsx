import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { emptyFormValues } from "./project-fields";
import type { ProjectField, ProjectFormValues } from "./project-fields";
import { appError, recordFocus } from "./project-fakes";
import { useProjectForm } from "./use-project-form";

afterEach(cleanup);

type Form = ReturnType<typeof useProjectForm>;
// revision は欄を作り直す key（直すモーダルで版が変わったとき）
type Props = { error?: unknown; dialogOpen?: boolean; initial?: ProjectFormValues; revision?: number };

const empty = emptyFormValues;
// 名前の上限の文字数（ui.md）
const nameMax = 100;
const nameRule = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";

// フックの今の答えを外へ出し、dialog の中の form に欄（フォーカスの行き先）と、欄に結んだ誤りの文だけを置く。
// onSubmit は、送った値を残し、answer に入れた欄を返す
function renderForm(props: Props = {}) {
  const sent: ProjectFormValues[] = [];
  let invalidCount = 0;
  const answer: { field: ProjectField | undefined } = { field: undefined };
  const latest: { current: Form | null } = { current: null };
  function Harness({ error = null, dialogOpen = false, initial = empty }: Props) {
    latest.current = useProjectForm({
      initial,
      error,
      onSubmit: (values) => {
        sent.push(values);
        return Promise.resolve(answer.field);
      },
      onInvalid: () => {
        invalidCount += 1;
      },
    });
    const {
      formRef,
      nameRef,
      descriptionRef,
      rootTemplateRef,
      deriveTemplateRef,
      voiceRef,
      nameError,
      descriptionError,
    } = latest.current;
    return (
      <dialog open={dialogOpen}>
        <button type="button">ほかの所</button>
        <form ref={formRef}>
          <input
            aria-label="名前"
            ref={nameRef}
            aria-invalid={nameError === undefined ? undefined : true}
            aria-describedby={nameError === undefined ? undefined : "name-error"}
          />
          {nameError === undefined ? null : <p id="name-error">{nameError}</p>}
          <input
            aria-label="説明"
            ref={descriptionRef}
            aria-invalid={descriptionError === undefined ? undefined : true}
            aria-describedby={descriptionError === undefined ? undefined : "description-error"}
          />
          {descriptionError === undefined ? null : <p id="description-error">{descriptionError}</p>}
          <select aria-label="元の動画の既定" ref={rootTemplateRef} />
          <select aria-label="派生の既定" ref={deriveTemplateRef} />
          <select aria-label="声" ref={voiceRef} />
        </form>
      </dialog>
    );
  }
  const view = render(<Harness key={props.revision} {...props} />);
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const submit = async (name: string) => {
    act(() => {
      hook().change("name")(name);
    });
    await act(async () => {
      await hook().submit();
    });
  };
  return {
    hook,
    submit,
    sent,
    answer,
    invalidCount: () => invalidCount,
    rerender: (next: Props) => {
      view.rerender(<Harness key={next.revision} {...next} />);
    },
  };
}

describe("useProjectForm の開いたときのフォーカス", () => {
  it("閉じた dialog の中で付いたら、名前の欄に autofocus を付けて showModal に移させる", () => {
    renderForm();

    const name = screen.getByLabelText<HTMLInputElement>("名前");
    expect(name.autofocus).toBe(true);
    expect(document.activeElement).not.toBe(name);
  });

  const remounts: Array<{ name: string; error: unknown; wantFocus: string }> = [
    { name: "誤りが無ければ名前の欄へ移る", error: null, wantFocus: "名前" },
    { name: "Banner の誤りなら名前の欄へ移る", error: appError("REVISION_CONFLICT"), wantFocus: "名前" },
    { name: "欄の誤りが出たままなら、その欄へ移る", error: appError("PROJECT_INVALID_DESCRIPTION"), wantFocus: "説明" },
  ];

  for (const tt of remounts) {
    it(`開いた dialog の中で作り直したら（直すモーダルで新しい版の欄にしたとき）、${tt.name}`, () => {
      const { rerender } = renderForm({ dialogOpen: true, revision: 1 });
      screen.getByRole("button", { name: "ほかの所" }).focus();

      rerender({ dialogOpen: true, revision: 2, error: tt.error });

      expect(document.activeElement).toBe(screen.getByLabelText(tt.wantFocus));
    });
  }

  it("誤りの答えと版の変化が続けて来たら、名前の欄を経ずに、誤りを結んだ説明の欄へ移る", async () => {
    const { submit, answer, rerender } = renderForm({ dialogOpen: true, revision: 1 });
    const descriptionText = "説明が長すぎます。1000文字以下にしてください。";
    const marks = recordFocus();
    answer.field = "description";

    // 中核の誤りを描いてから欄を返す（use-project-edit の形）
    rerender({ dialogOpen: true, revision: 1, error: appError("PROJECT_INVALID_DESCRIPTION") });
    await submit("確率");
    rerender({ dialogOpen: true, revision: 2, error: appError("PROJECT_INVALID_DESCRIPTION") });

    expect(document.activeElement).toBe(screen.getByLabelText("説明"));
    expect(marks).toEqual([
      { label: "説明", invalid: "true", description: descriptionText },
      { label: "説明", invalid: "true", description: descriptionText },
    ]);
  });

  it("開いた dialog の中で描き直しても、移ったフォーカスを名前の欄へ戻さない", () => {
    const { rerender } = renderForm({ dialogOpen: true });
    screen.getByLabelText<HTMLInputElement>("説明").focus();

    rerender({ dialogOpen: true, error: appError("INTERNAL") });

    expect(document.activeElement).toBe(screen.getByLabelText("説明"));
  });
});

describe("useProjectForm の送る前の名前の検査", () => {
  const cases: Array<{ name: string; input: string; wantSent: boolean }> = [
    { name: "空なら送らない", input: "", wantSent: false },
    { name: "空白だけなら送らない", input: "   ", wantSent: false },
    { name: "上限より1文字多いなら送らない", input: "あ".repeat(nameMax + 1), wantSent: false },
    { name: "上限ちょうどなら送る", input: "あ".repeat(nameMax), wantSent: true },
    { name: "前後の空白を除いて1文字なら、入れたまま送る", input: " 確 ", wantSent: true },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { hook, submit, sent, invalidCount } = renderForm({ dialogOpen: true });
      screen.getByRole("button", { name: "ほかの所" }).focus();
      const marks = recordFocus();

      await submit(tt.input);

      if (tt.wantSent) {
        expect(sent).toEqual([{ ...empty, name: tt.input }]);
        expect(hook().nameError).toBeUndefined();
        expect(invalidCount()).toBe(0);
        return;
      }
      expect(sent).toEqual([]);
      expect(invalidCount()).toBe(1);
      expect(hook().nameError).toBe(nameRule);
      // 誤りを結んでから名前の欄へ移る
      expect(document.activeElement).toBe(screen.getByLabelText("名前"));
      expect(marks.at(-1)).toEqual({ label: "名前", invalid: "true", description: nameRule });
    });
  }

  it("検査に落ちた後に名前を直すと、誤りが消える", async () => {
    const { hook, submit } = renderForm();

    await submit("");
    act(() => {
      hook().change("name")("確率");
    });

    expect(hook().nameError).toBeUndefined();
  });
});

describe("useProjectForm の送った結果", () => {
  const cases: Array<{ name: string; field: ProjectField | undefined; wantFocus: string }> = [
    { name: "名前の誤りなら名前の欄へ戻す", field: "name", wantFocus: "名前" },
    { name: "説明の誤りなら説明の欄へ戻す", field: "description", wantFocus: "説明" },
    { name: "元の動画の既定の誤りならその欄へ戻す", field: "defaultRootTemplate", wantFocus: "元の動画の既定" },
    { name: "派生の既定の誤りならその欄へ戻す", field: "defaultDeriveTemplate", wantFocus: "派生の既定" },
    { name: "声の誤りなら声の欄へ戻す", field: "voice", wantFocus: "声" },
    { name: "欄の誤りでなければ、フォーカスを動かさない", field: undefined, wantFocus: "ほかの所" },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { submit, answer } = renderForm({ dialogOpen: true });
      screen.getByRole("button", { name: "ほかの所" }).focus();
      answer.field = tt.field;

      await submit("確率");

      expect(document.activeElement).toBe(
        screen.queryByLabelText(tt.wantFocus) ?? screen.getByRole("button", { name: tt.wantFocus }),
      );
    });
  }

  const errors: Array<{ name: string; code: string; want: Partial<Form> }> = [
    {
      name: "名前のコードは名前の欄の下に出す",
      code: "PROJECT_INVALID_NAME",
      want: {
        nameError: "名前が正しくありません。前後の空白を除いて、1文字以上100文字以下で入れてください。",
        bannerText: null,
      },
    },
    {
      name: "説明のコードは説明の欄の下に出す",
      code: "PROJECT_INVALID_DESCRIPTION",
      want: { descriptionError: "説明が長すぎます。1000文字以下にしてください。", bannerText: null },
    },
    {
      name: "既定のテンプレートのコードはその欄の下に出す",
      code: "PROJECT_INVALID_DEFAULT_DERIVE_TEMPLATE_ID",
      want: {
        deriveTemplateError:
          "このテンプレートは派生の既定にできません。保存した派生用のテンプレートを選び直してください。",
        bannerText: null,
      },
    },
    {
      name: "声のコードは声の欄の下に出す",
      code: "PROJECT_INVALID_VOICE",
      want: {
        voiceError: "この声は選べません。登録した声か、VOICEVOX にある話者を選び直してください。",
        bannerText: null,
      },
    },
    {
      name: "ほかのコードは Banner に出す",
      code: "PROJECT_NOT_FOUND",
      want: {
        nameError: undefined,
        bannerText: {
          title: "プロジェクトが見つかりませんでした。",
          description: "プロジェクトの一覧から選び直してください。",
        },
      },
    },
  ];

  for (const tt of errors) {
    it(tt.name, () => {
      const { hook } = renderForm({ error: appError(tt.code) });

      expect(hook()).toMatchObject(tt.want);
    });
  }
});
