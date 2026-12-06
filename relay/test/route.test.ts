import { describe, expect, it } from "vitest";

import { routeRequest } from "../src/route";

describe("routeRequest", () => {
  it.each([
    { name: "スマホのつなぎ込み", method: "POST", pathname: "/api/pair", area: "api" },
    { name: "スマホの操作", method: "POST", pathname: "/api/op", area: "api" },
    { name: "知らせの登録", method: "PUT", pathname: "/api/push", area: "api" },
    { name: "PC の常時の接続", method: "GET", pathname: "/pc/connect", area: "pc" },
    { name: "公開の情報を置く", method: "PUT", pathname: "/pc/maps/intro", area: "pc" },
    { name: "公開の情報を消す", method: "DELETE", pathname: "/pc/maps/intro", area: "pc" },
    { name: "公開の画像を置く", method: "PUT", pathname: "/pc/images/intro/abc", area: "pc" },
    { name: "公開中の一覧", method: "GET", pathname: "/pub/projects", area: "pub" },
    { name: "マップの情報", method: "POST", pathname: "/pub/maps/intro", area: "pub" },
    { name: "公開ページの画像", method: "GET", pathname: "/pub/images/intro/abc", area: "pub" },
  ])("$name は窓口 $area に渡す", ({ method, pathname, area }) => {
    expect(routeRequest({ method, pathname })).toStrictEqual({
      kind: "endpoint",
      area,
    });
  });

  it.each([
    { name: "窓口の表に無い経路", method: "GET", pathname: "/api/unknown", want: "not_found" },
    { name: "経路の始まりだけ", method: "GET", pathname: "/api/", want: "not_found" },
    { name: "住所の値が足りない", method: "GET", pathname: "/pub/images/intro", want: "not_found" },
    { name: "住所の値が多い", method: "POST", pathname: "/pub/maps/intro/extra", want: "not_found" },
    { name: "窓口に許されない方法", method: "GET", pathname: "/api/pair", want: "method_not_allowed" },
    { name: "GET の窓口への HEAD", method: "HEAD", pathname: "/pub/projects", want: "method_not_allowed" },
  ])("$name", ({ method, pathname, want }) => {
    expect(routeRequest({ method, pathname }).kind).toBe(want);
  });
});
