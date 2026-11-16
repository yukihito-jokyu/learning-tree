// 本番の取り次ぎ役の設定（wrangler.prod.jsonc）を、手元の設定（wrangler.jsonc）と公開の住所から作る。
// 使い方: PUBLIC_HOST=study.example.com node scripts/prod-config.mjs
// 住所は、Cloudflare のアカウントにあるゾーン（ドメイン）の中で、まだ使っていないものにする。
// 公開ページ・PC の接続・スマホアプリの窓口は、この 1 つの住所で受ける（学習者が決めた）。
// CI（main への merge）と、PC アプリの配備の命令の両方がこれを使う。秘密の値はここに入れない（T023）。
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const HOST = /^(?=.{1,253}$)([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$/;
const host = (name) => {
  const v = (process.env[name] ?? "").trim().toLowerCase();
  if (!HOST.test(v)) {
    console.error(`${name} の形が違う: "${v}"`);
    process.exit(1);
  }
  return v;
};
const publicHost = host("PUBLIC_HOST");

// wrangler.jsonc は行の注釈と末尾のカンマを含むので、それらを外してから読む。
const src = readFileSync(join(here, "..", "wrangler.jsonc"), "utf8")
  .replace(/^\s*\/\/.*$/gm, "")
  .replace(/,(\s*[}\]])/g, "$1");
const cfg = JSON.parse(src);

cfg.$schema = "node_modules/wrangler/config-schema.json";
cfg.vars = { PUBLIC_HOST: publicHost }; // DEV_REPORT は本番に入れない
cfg.routes = [{ pattern: publicHost, custom_domain: true }];
cfg.workers_dev = false;
cfg.preview_urls = false; // 版の URL からは、住所の振り分けが働かず全て 404 になるため出さない

const out = join(here, "..", "wrangler.prod.jsonc");
writeFileSync(out, `// scripts/prod-config.mjs が作る。手で直さない。\n${JSON.stringify(cfg, null, 2)}\n`);
console.log(`書いた: ${out}（${publicHost}）`);
