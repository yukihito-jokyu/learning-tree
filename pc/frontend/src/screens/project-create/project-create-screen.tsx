import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { showToast } from "@learning-tree/ui/components/toast";
import { TextField } from "@learning-tree/ui/components/text-field";
import { errorCode, errorMessage, errorReason } from "../../error-messages";
import { useCreateProjectMutation } from "../../queries/project";

const invalidNameCode = "PROJECT_INVALID_NAME";
const invalidDescriptionCode = "PROJECT_INVALID_DESCRIPTION";
const maxNameLength = 100;
// 送る前の検査に落ちたときに名前の欄の下に出す文
const nameRuleText = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";

// 名前の入力検査（ui.md）。前後の空白を除いて1文字以上100文字以下。中核でも同じ検査をする
function nameIsValid(name: string): boolean {
  // 中核と同じく、文字を Unicode の符号位置で数える
  const length = Array.from(name.trim()).length;
  return length >= 1 && length <= maxNameLength;
}

// 誤りの文を、入力欄の下に出すもの（名前・説明）と Banner に出すものに分ける
function splitError(error: unknown) {
  if (error === null) {
    return { nameError: undefined, descriptionError: undefined, bannerText: null };
  }
  const code = errorCode(error);
  const text = errorMessage(error);
  const fieldText = `${text.title}${text.description}`;
  if (code === invalidNameCode) {
    return { nameError: fieldText, descriptionError: undefined, bannerText: null };
  }
  if (code === invalidDescriptionCode) {
    return { nameError: undefined, descriptionError: fieldText, bannerText: null };
  }
  const reason = errorReason(error);
  return {
    nameError: undefined,
    descriptionError: undefined,
    bannerText: reason === undefined ? text : { title: text.title, description: `${text.description}（${reason}）` },
  };
}

// プロジェクトを作る画面。作るとそのプロジェクトの画面を開く
export function ProjectCreateScreen() {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [nameChecked, setNameChecked] = useState(false);
  const mutation = useCreateProjectMutation();
  const navigate = useNavigate();
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);

  // 開いたら名前の欄へ移る（ui.md）
  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  const { nameError: savedNameError, descriptionError, bannerText } = splitError(mutation.error);
  // 送る前の検査に落ちたときは、中核の答えより先に名前の欄の下に出す
  const nameError = nameChecked && !nameIsValid(name) ? nameRuleText : savedNameError;

  // 誤りは該当の欄へ戻す（ui.md）
  useEffect(() => {
    if (savedNameError !== undefined) {
      nameRef.current?.focus();
    } else if (descriptionError !== undefined) {
      descriptionRef.current?.focus();
    }
  }, [savedNameError, descriptionError]);

  const submit = (event: SyntheticEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!nameIsValid(name)) {
      setNameChecked(true);
      mutation.reset();
      nameRef.current?.focus();
      return;
    }
    setNameChecked(false);
    mutation.mutate(
      { name, description },
      {
        onSuccess: (res) => {
          if (res === null) {
            return;
          }
          showToast({ message: "作りました" });
          void navigate({ to: "/projects/$projectId", params: { projectId: res.projectId } });
        },
      },
    );
  };

  return (
    <div className="flex max-w-3xl flex-col gap-6 p-8">
      <h1 className="text-title">プロジェクトを作る</h1>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <form noValidate onSubmit={submit} className="flex flex-col gap-6">
        <TextField
          ref={nameRef}
          label="名前"
          value={name}
          error={nameError}
          onChange={(event) => {
            setName(event.target.value);
          }}
        />
        <TextField
          ref={descriptionRef}
          label="説明（なくてもかまいません）"
          value={description}
          error={descriptionError}
          onChange={(event) => {
            setDescription(event.target.value);
          }}
        />
        <div className="flex gap-3">
          <Button type="submit" pending={mutation.isPending}>
            作る
          </Button>
          <Link to="/projects" className={buttonVariants({ variant: "outline" })}>
            やめる
          </Link>
        </div>
      </form>
    </div>
  );
}
