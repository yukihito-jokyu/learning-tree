import { createLink } from "@tanstack/react-router";
import { ListRow } from "@learning-tree/ui/components/list-row";

// 一覧の1行。押すとその動画を再生する住所（同じ画面の問い合わせ v・t）へ移るリンクにする
export const RowLink = createLink(ListRow);
