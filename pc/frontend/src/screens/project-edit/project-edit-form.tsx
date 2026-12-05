import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { showToast } from "@learning-tree/ui/components/toast";
import { TextField } from "@learning-tree/ui/components/text-field";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { nameIsValid, nameRuleText, splitProjectError } from "../../project-fields";
import type { useUpdateProjectMutation } from "../../queries/project";

type ProjectEditFormProps = {
  // 欄の初めの値と、直すときに送る版
  project: ProjectResponse;
  mutation: ReturnType<typeof useUpdateProjectMutation>;
};

// 名前と説明の欄と、保存するボタン。保存すると一覧へ戻る。欄の誤り以外は欄の上に Banner で出す
export function ProjectEditForm({ project, mutation }: ProjectEditFormProps) {
  const [name, setName] = useState(project.name);
  const [description, setDescription] = useState(project.description);
  const [nameChecked, setNameChecked] = useState(false);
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
      { projectId: project.id, name, description, expectedRevision: project.revision },
      {
        onSuccess: () => {
          showToast({ message: "保存しました" });
          void navigate({ to: "/projects" });
        },
      },
    );
  };

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-6">
      {/* REVISION_CONFLICT は読み直して欄を作り直した後も出し続ける（変更は画面の側で持つ） */}
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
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
          保存する
        </Button>
        <Link to="/projects" className={buttonVariants({ variant: "outline" })}>
          やめる
        </Link>
      </div>
    </form>
  );
}
