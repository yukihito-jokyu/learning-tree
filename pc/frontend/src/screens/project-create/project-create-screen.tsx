import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { showToast } from "@learning-tree/ui/components/toast";
import { TextField } from "@learning-tree/ui/components/text-field";
import { nameIsValid, nameRuleText, splitProjectError } from "../../project-fields";
import { useCreateProjectMutation } from "../../queries/project";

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

  const { nameError: savedNameError, descriptionError, bannerText } = splitProjectError(mutation.error);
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
