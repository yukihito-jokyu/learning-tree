import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";

afterEach(cleanup);

describe("EmptyState", () => {
  it.each([
    { name: "ボタンを渡せば題と説明の下に出す", action: <button type="button">作る</button>, wantButtons: 1 },
    { name: "ボタンを渡さなければ出さない", action: undefined, wantButtons: 0 },
  ])("$name", ({ action, wantButtons }) => {
    const { container } = render(
      <EmptyState icon={<FolderTreeIcon />} title="まだありません。" description="作ってください。" action={action} />,
    );
    // アイコンは台に乗せず、muted の色で出す
    const iconWrap = container.querySelector("svg")?.parentElement;
    expect(iconWrap?.classList).toContain("text-muted-foreground");
    expect(iconWrap?.classList).not.toContain("bg-muted");
    expect(screen.getByText("まだありません。")).toBeTruthy();
    expect(screen.getByText("作ってください。")).toBeTruthy();
    expect(screen.queryAllByRole("button")).toHaveLength(wantButtons);
  });
});
