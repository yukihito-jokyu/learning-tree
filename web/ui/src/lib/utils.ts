import { createCn } from "cn/config";

// 晴天の文字の8段と影の2つ（globals.css のトークン）。教えないと text-label を文字の色、shadow-card を影の色とみなし、
// text-destructive や shadow-destructive と重ねたときに片方が消える
const typeScale = ["title", "heading", "subheading", "button", "body", "label", "caption", "micro"];
const shadows = ["card", "press"];

export const cn = createCn({
  extend: { classGroups: { "font-size": [{ text: typeScale }], shadow: [{ shadow: shadows }] } },
});
