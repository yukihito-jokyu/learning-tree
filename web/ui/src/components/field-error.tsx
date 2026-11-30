import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";

// 入力欄の下に出す文と印。入力欄の側が aria-invalid・aria-describedby={id}・border-destructive を付ける
type FieldErrorProps = {
  id: string;
  message: string;
};

export function FieldError({ id, message }: FieldErrorProps) {
  if (message === "") {
    return null;
  }
  return (
    <p id={id} className="flex items-center gap-1 text-label text-destructive">
      <CircleAlertIcon className="size-5" />
      {message}
    </p>
  );
}
