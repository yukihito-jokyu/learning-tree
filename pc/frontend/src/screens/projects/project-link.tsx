import { createLink } from "@tanstack/react-router";
import { ListRow } from "@learning-tree/ui/components/list-row";

// 一覧の1行。住所の移り方は Link が持ち、見た目は ListRow が持つ
export const ProjectLink = createLink(ListRow);
