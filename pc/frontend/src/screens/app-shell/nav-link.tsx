import { createLink } from "@tanstack/react-router";
import { NavItem } from "@learning-tree/ui/components/nav-item";

// 左のメニューの1項目。住所の移り方は Link が持ち、今の住所なら aria-current="page" を NavItem に渡す
export const NavLink = createLink(NavItem);
