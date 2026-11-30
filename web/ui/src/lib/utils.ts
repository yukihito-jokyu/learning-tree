import { createCn } from "cn/config";

// 晴天の文字の8段（globals.css のトークン）。教えないと text-label などを色のクラスとみなし、
// text-destructive と重ねたときに片方が消える
const typeScale = ["title", "heading", "subheading", "button", "body", "label", "caption", "micro"];

export const cn = createCn({
  extend: { classGroups: { "font-size": [{ text: typeScale }] } },
});
