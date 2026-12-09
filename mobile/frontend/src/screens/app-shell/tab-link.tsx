import { createLink } from "@tanstack/react-router";
import { TabBarItem } from "@learning-tree/ui/components/tab-bar";

// TabBar の1項目。住所の移り方は Link が持ち、今の住所なら aria-current="page" を TabBarItem に渡す
export const TabLink = createLink(TabBarItem);
