// tokens.json（晴天のデザインシステム）から CSS の変数を作る。tokens.json を唯一の元にし、手で CSS を直さない。
// 明は :root、暗は「端末が暗で、利用者が明を選んでいないとき」と「利用者が暗を選んだとき」の 2 か所に出す。
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const dir = path.dirname(fileURLToPath(import.meta.url));
const t = JSON.parse(fs.readFileSync(path.join(dir, "..", "tokens.json"), "utf8"));
const light = [];
const dark = [];
for (const tok of t.color.tokens) {
  const v = typeof tok.value === "string" ? { light: tok.value } : tok.value;
  light.push(`  --${tok.name}: ${v.light};`);
  if (v.dark) dark.push(`  --${tok.name}: ${v.dark};`);
}
for (const fam of ["spacing", "radius", "breakpoint", "size", "duration", "easing", "zIndex", "shadow"]) {
  for (const tok of t[fam]?.tokens ?? []) {
    if (typeof tok.value === "object") {
      light.push(`  --${tok.name}: ${tok.value.light};`);
      if (tok.value.dark) dark.push(`  --${tok.name}: ${tok.value.dark};`);
    } else {
      light.push(`  --${tok.name}: ${tok.value};`);
    }
  }
}
light.push(`  --font-sans: ${t.type.families.sans};`);
for (const g of t.type.groups) {
  for (const s of g.styles) {
    light.push(
      `  --${s.name}-size: ${s.fontSize};`,
      `  --${s.name}-line: ${s.lineHeight};`,
      `  --${s.name}-weight: ${s.fontWeight};`,
    );
  }
}
const css = `/* 晴天 — tokens.json から scripts/gen-tokens.mjs で作った。手で直さない。 */
:root {
  color-scheme: light;
${light.join("\n")}
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]) {
    color-scheme: dark;
${dark.map((l) => "  " + l).join("\n")}
  }
}
:root[data-theme="dark"] {
  color-scheme: dark;
${dark.join("\n")}
}
@media (prefers-reduced-motion: reduce) {
  :root { --dur-press: 0ms; --dur-base: 0ms; --dur-enter: 0ms; --dur-stagger: 0ms; }
}
`;
fs.writeFileSync(path.join(dir, "..", "src", "tokens.css"), css);
console.log(`tokens.css: ${light.length} light, ${dark.length} dark`);
