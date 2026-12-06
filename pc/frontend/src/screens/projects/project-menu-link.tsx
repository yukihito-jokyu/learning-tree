import { createLink } from "@tanstack/react-router";
import { MenuLink } from "@learning-tree/ui/components/menu";

// 「…」のメニューの、ほかの画面へ移る項目。住所の移り方は Link が持ち、見た目は MenuLink が持つ
export const ProjectMenuLink = createLink(MenuLink);
