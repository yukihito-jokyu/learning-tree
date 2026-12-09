// 再生の枠（PC の画面）と、YouTube の埋め込みの再生の部品（IFrame Player API の YT.Player）をつなぐ。
// 中核が 127.0.0.1 で配る埋め込みだけのページ（embed.go の EmbedHandler）に入れる。YouTube は wails:// の画面では
// Referer が無く埋め込めないので、画面はこのページを iframe で開き、motion-bridge.js と同じ知らせで postMessage でやり取りする。
//   画面 → 動画：{ type: "motion:start", startMs }（その時刻へ移して再生する）・{ type: "motion:toggle" }（一時停止と再生）
//   動画 → 画面：motion:hello（つないだ）・motion:ready（再生の部品がそろった）・motion:failed（読み込めなかった）・
//               { type: "motion:position", ms, playing }（0.5秒ごとに、変わったときだけ）
(() => {
  "use strict";

  // 再生中は0.5秒ごとに位置を読む（設計書の「動画を再生し再生した範囲を記録する」の3）
  const positionIntervalMs = 500;
  const msPerSecond = 1000;
  // YT.PlayerState.PLAYING の値
  const statePlaying = 1;

  /**
   * 使う YouTube の再生の部品の形
   * @typedef {{ seekTo: (seconds: number, allowSeekAhead: boolean) => void, playVideo: () => void, pauseVideo: () => void,
   *   getCurrentTime: () => number, getPlayerState: () => number }} YouTubePlayer
   */

  const playerMethods = ["seekTo", "playVideo", "pauseVideo", "getCurrentTime", "getPlayerState"];

  /**
   * @param {unknown} value
   * @returns {value is YouTubePlayer}
   */
  const isYouTubePlayer = (value) =>
    typeof value === "object" &&
    value !== null &&
    playerMethods.every((name) => typeof Reflect.get(value, name) === "function");

  // 再生の枠を置いた画面。画面のオリジンは OS ごとに違う（wails://localhost・http://wails.localhost）ので、決めずに送る
  const screen = globalThis.parent;

  /** @param {object} message */
  const send = (message) => {
    screen.postMessage(message, "*");
  };

  const mount = document.querySelector("#player");
  const videoId = mount instanceof HTMLElement ? (mount.dataset.videoId ?? "") : "";

  /** @type {YouTubePlayer | null} */
  let player = null;
  // 部品がそろう前に頼まれた再生の時刻。そろったらその時刻から再生する
  /** @type {number | null} */
  let pendingStartMs = null;
  let failed = false;

  const fail = () => {
    if (!failed) {
      failed = true;
      send({ type: "motion:failed" });
    }
  };

  let last = { ms: -1, playing: false };
  /** @param {YouTubePlayer} ready */
  const sendPosition = (ready) => {
    const ms = Math.round(ready.getCurrentTime() * msPerSecond);
    if (!Number.isFinite(ms) || ms < 0) {
      return;
    }
    const playing = ready.getPlayerState() === statePlaying;
    if (ms !== last.ms || playing !== last.playing) {
      last = { ms, playing };
      send({ type: "motion:position", ms, playing });
    }
  };

  /**
   * @param {YouTubePlayer} ready
   * @param {number} startMs
   */
  const start = (ready, startMs) => {
    ready.seekTo(startMs / msPerSecond, true);
    ready.playVideo();
    sendPosition(ready);
  };

  /** @param {YouTubePlayer} ready */
  const onReady = (ready) => {
    player = ready;
    send({ type: "motion:ready" });
    if (pendingStartMs !== null) {
      start(ready, pendingStartMs);
      pendingStartMs = null;
    }
    setInterval(() => {
      sendPosition(ready);
    }, positionIntervalMs);
  };

  // IFrame Player API が読み込み終えると呼ぶ。部品を作り、そろったら onReady、動画を出せなければ motion:failed を送る
  Reflect.set(globalThis, "onYouTubeIframeAPIReady", () => {
    /** @type {unknown} */
    const yt = Reflect.get(globalThis, "YT");
    /** @type {unknown} */
    const Player = typeof yt === "object" && yt !== null ? Reflect.get(yt, "Player") : undefined;
    if (typeof Player !== "function" || videoId === "") {
      fail();
      return;
    }
    // 作った部品は onReady の引数の target でも受け取れるが、形を確かめてから使う
    /** @type {unknown} */
    const created = Reflect.construct(Player, [
      "player",
      {
        videoId,
        width: "100%",
        height: "100%",
        playerVars: { playsinline: 1, rel: 0 },
        events: {
          /** @param {{ target: unknown }} event */
          onReady: (event) => {
            if (isYouTubePlayer(event.target)) {
              onReady(event.target);
            } else {
              fail();
            }
          },
          onError: fail,
        },
      },
    ]);
    if (typeof created !== "object" || created === null) {
      fail();
    }
  });

  const toggle = () => {
    if (player === null) {
      return;
    }
    if (player.getPlayerState() === statePlaying) {
      player.pauseVideo();
    } else {
      player.playVideo();
    }
    sendPosition(player);
  };

  globalThis.addEventListener("message", (event) => {
    /** @type {unknown} */
    const data = event.data;
    if (event.source !== screen || typeof data !== "object" || data === null || !("type" in data)) {
      return;
    }
    if (data.type === "motion:start" && "startMs" in data && typeof data.startMs === "number") {
      if (player === null) {
        pendingStartMs = data.startMs;
      } else {
        start(player, data.startMs);
      }
    } else if (data.type === "motion:toggle") {
      toggle();
    }
  });

  send({ type: "motion:hello" });

  // IFrame Player API の台本を読み込む。ページの CSP は書き込んだ台本の外の inline の処理を許さないので、ここで足す。
  // 読めなかった（ネットにつながっていない）ときは、すぐに読み込めなかったと知らせる
  const api = mount instanceof HTMLElement ? (mount.dataset.api ?? "") : "";
  const loader = document.createElement("script");
  loader.src = api;
  loader.addEventListener("error", fail);
  document.body.append(loader);
})();
