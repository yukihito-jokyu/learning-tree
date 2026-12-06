import { describe, expect, it } from "vitest";

import { routeRequest } from "../src/route";

const publicHost = "relay.example.com";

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
    expect(routeRequest({ hostname: publicHost, method, pathname }, publicHost)).toStrictEqual({
      kind: "endpoint",
      area,
    });
  });

  it.each([
    { name: "住所の大文字と小文字は区別しない", hostname: "Relay.Example.com", want: "endpoint" },
    { name: "公開の住所でない", hostname: "other.example.com", want: "not_found" },
    { name: "workers.dev の住所", hostname: "learning-tree-relay.example.workers.dev", want: "not_found" },
  ])("$name", ({ hostname, want }) => {
    expect(routeRequest({ hostname, method: "GET", pathname: "/pub/projects" }, publicHost).kind).toBe(want);
  });

  it.each([
    { name: "窓口の表に無い経路", method: "GET", pathname: "/api/unknown", want: "not_found" },
    { name: "経路の始まりだけ", method: "GET", pathname: "/api/", want: "not_found" },
    { name: "住所の値が足りない", method: "GET", pathname: "/pub/images/intro", want: "not_found" },
    { name: "住所の値が多い", method: "POST", pathname: "/pub/maps/intro/extra", want: "not_found" },
    { name: "窓口に許されない方法", method: "GET", pathname: "/api/pair", want: "method_not_allowed" },
    { name: "GET の窓口への HEAD", method: "HEAD", pathname: "/pub/projects", want: "method_not_allowed" },
  ])("$name", ({ method, pathname, want }) => {
    expect(routeRequest({ hostname: publicHost, method, pathname }, publicHost).kind).toBe(want);
  });

  it("住所と方法がともに違うときは、先に検査する住所で断る", () => {
    const route = routeRequest({ hostname: "other.example.com", method: "GET", pathname: "/api/pair" }, publicHost);
    expect(route.kind).toBe("not_found");
  });
});
