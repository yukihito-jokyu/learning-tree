import { createLink } from "@tanstack/react-router";
import { ListRow } from "@learning-tree/ui/components/list-row";

// 一覧の1行。行き先へ移るリンクにする
export const RowLink = createLink(ListRow);
