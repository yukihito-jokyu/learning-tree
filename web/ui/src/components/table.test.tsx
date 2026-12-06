import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@learning-tree/ui/components/table";

afterEach(cleanup);

function renderTable() {
  render(
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>順番</TableHead>
          <TableHead>動画</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow data-state="selected">
          <TableCell>1</TableCell>
          <TableCell>行列の固有値</TableCell>
        </TableRow>
      </TableBody>
    </Table>,
  );
}

describe("Table", () => {
  it.each([
    {
      name: "表は bg-card の rounded-lg のパネルに入る",
      find: () => screen.getByRole("table").parentElement,
      wantClasses: ["bg-card", "rounded-lg", "border-border"],
    },
    {
      name: "見出しは text-xs font-bold text-muted-foreground",
      find: () => screen.getByRole("columnheader", { name: "順番" }),
      wantClasses: ["text-xs", "font-bold", "text-muted-foreground"],
    },
    {
      name: "セルの高さは h-13",
      find: () => screen.getByRole("cell", { name: "行列の固有値" }),
      wantClasses: ["h-13"],
    },
    {
      name: "選んだ行は bg-accent、区切りは border-border",
      find: () => screen.getByRole("row", { name: "1 行列の固有値" }),
      wantClasses: ["data-[state=selected]:bg-accent", "border-border"],
    },
    {
      name: "ホバーの地は tbody の行に付ける",
      find: () => screen.getByRole("cell", { name: "1" }).closest("tbody"),
      wantClasses: ["[&_tr:hover]:bg-accent"],
    },
  ])("$name", ({ find, wantClasses }) => {
    renderTable();
    const element = find();
    for (const name of wantClasses) {
      expect(element?.classList).toContain(name);
    }
  });

  it.each([
    {
      name: "ホバーの地は tbody の行にだけ付け、見出しの行には付けない",
      find: () => screen.getByRole("row", { name: "順番 動画" }),
      notClasses: ["hover:bg-accent"],
    },
    {
      name: "部品は1列目を太字にしない（太字は使う側が付ける）",
      find: () => screen.getByRole("cell", { name: "1" }).closest("tbody"),
      notClasses: ["[&_td:first-child]:font-bold"],
    },
  ])("$name", ({ find, notClasses }) => {
    renderTable();
    const element = find();
    for (const name of notClasses) {
      expect(element?.classList).not.toContain(name);
    }
  });
});
