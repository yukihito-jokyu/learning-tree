import { FieldError } from "@learning-tree/ui/components/field-error";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import type {
  ProjectResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { DeriveSource } from "./derive-source";
import type { useRequestForm } from "./use-request-form";

type Form = ReturnType<typeof useRequestForm>;

// 元の動画の題と解説する内容
export function RootFields({ form }: { form: Form }) {
  return (
    <>
      <TextField
        ref={form.refOf("title")}
        label="題"
        value={form.title}
        onChange={(event) => {
          form.changeTitle(event.target.value);
        }}
        error={form.errors.title}
        placeholder="例:第4回 bufio"
      />
      <TextArea
        ref={form.refOf("description")}
        label="解説する内容"
        value={form.description}
        onChange={(event) => {
          form.changeDescription(event.target.value);
        }}
        error={form.errors.description}
        rows={4}
        placeholder="例:まとめて読み書きするしくみ"
      />
    </>
  );
}

type DeriveFieldsProps = {
  form: Form;
  project: ProjectResponse;
  parent: VideoResponse | undefined;
  parentLoading: boolean;
};

const termErrorId = "request-term-error";
const timeErrorId = "request-time-error";

// 2対1に並べた欄の誤りは、欄の中ではなく並びの下に幅いっぱいで出す（デザインの PhoneRequest2.dc.html。時刻の文が長く、
// 狭い欄の中では折り返して読みにくいため）。欄には誤りの枠と、下の文への結びを付ける
function invalidProps(error: string | undefined, errorId: string) {
  return error === undefined
    ? {}
    : { "aria-invalid": true, "aria-describedby": errorId, className: "border-destructive" };
}

// 派生の切り出し元と、用語と時刻（デザインの2対1の並び）
export function DeriveFields({ form, project, parent, parentLoading }: DeriveFieldsProps) {
  return (
    <>
      <DeriveSource
        project={project}
        parent={parent}
        loading={parentLoading}
        cutTimeMs={form.cutTimeMs}
        error={form.errors.parent}
        linkRef={form.refOf("parent")}
      />
      <div className="grid grid-cols-3 items-start gap-2.5">
        <div className="col-span-2">
          <TextField
            ref={form.refOf("term")}
            label="用語"
            value={form.term}
            onChange={(event) => {
              form.changeTerm(event.target.value);
            }}
            {...invalidProps(form.errors.term, termErrorId)}
            placeholder="例:io.Copy"
          />
        </div>
        <TextField
          ref={form.refOf("time")}
          label="時刻"
          value={form.time}
          onChange={(event) => {
            form.changeTime(event.target.value);
          }}
          {...invalidProps(form.errors.time, timeErrorId)}
          inputMode="numeric"
          placeholder="05:10"
        />
      </div>
      {form.errors.term === undefined ? null : <FieldError id={termErrorId} message={form.errors.term} />}
      {form.errors.time === undefined ? null : <FieldError id={timeErrorId} message={form.errors.time} />}
    </>
  );
}
