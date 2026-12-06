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
  ])("$name", ({ find, wantClasses }) => {
    renderTable();
    const element = find();
    for (const name of wantClasses) {
      expect(element?.classList).toContain(name);
    }
  });
});
