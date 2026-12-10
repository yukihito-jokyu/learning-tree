import { exports } from "cloudflare:workers";

// 各テストのファイルの前に、取り次ぎ役に1回だけ問い合わせて、入口を読み込んでおく（#275）。
// 入口は最初の exports.default.fetch で読み込まれ、その変換を最初のテストが5秒の上限の中で負う。
// 混んでいると変換に数十秒かかり、ファイルの最初のいくつかのテストが時間切れになる。
// setup には上限が無いので、ここで読み込んでおけば、テストの上限はテストの中身だけを測る。
// 問い合わせは窓口の無い経路にし、保存（storage）に触れない
await exports.default.fetch("https://relay.test/api/warm-up");
