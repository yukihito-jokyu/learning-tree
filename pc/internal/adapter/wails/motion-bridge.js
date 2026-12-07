// 再生の枠（PC の画面）と、motion-deck の動画の再生の部品（window.__motionPlayer）をつなぐ。
// 中核が動画の index.html を配るときに、body の閉じタグの前へこの中身を差し込む（video.go の VideoFileHandler）。
// 再生の枠は sandbox で別のオリジンにしてあり、画面は動画の中を直に読めないので、postMessage でやり取りする。
//   画面 → 動画：{ type: "motion:start", startMs }（その時刻へ移して再生する）・{ type: "motion:toggle" }（一時停止と再生）
//   動画 → 画面：motion:hello（つないだ）・motion:ready（再生の部品がそろった）・motion:failed（読み込めなかった）・
//               { type: "motion:position", ms, playing }（0.5秒ごとに、変わったときだけ）
(() => {
  "use strict";

  // 再生中は0.5秒ごとに位置を読む（設計書の「動画を再生し再生した範囲を記録する」の3）
  const positionIntervalMs = 500;
  // 再生の部品が出るまで待つ間隔と回数（10秒）。boot.js が部品を順に読み込んでから作るため
  const playerPollMs = 100;
  const playerPollTries = 100;
  // timeline.js に fps が無いときの motion-deck の既定
  const defaultFps = 30;
  const msPerSecond = 1000;

  /**
   * 使う再生の部品の形。seek と frame はフレームで数える
   * @typedef {{ seek: (frame: number) => void, play: () => void, pause: () => void, frame: number, playing: boolean }} MotionPlayer
   */

  const playerMethods = ["seek", "play", "pause"];

  /**
   * @param {object} value
   * @returns {value is MotionPlayer}
   */
  const isMotionPlayer = (value) =>
    playerMethods.every((name) => typeof Reflect.get(value, name) === "function") &&
    typeof Reflect.get(value, "frame") === "number" &&
    typeof Reflect.get(value, "playing") === "boolean";

  /** @returns {MotionPlayer | null} */
  const playerOf = () => {
    /** @type {unknown} */
    const player = Reflect.get(globalThis, "__motionPlayer");
    return typeof player === "object" && player !== null && isMotionPlayer(player) ? player : null;
  };

  /** @returns {number} */
  const fps = () => {
    /** @type {unknown} */
    const timeline = Reflect.get(globalThis, "MOTION_TIMELINE");
    return typeof timeline === "object" &&
      timeline !== null &&
      "fps" in timeline &&
      typeof timeline.fps === "number" &&
      Number.isFinite(timeline.fps) &&
      timeline.fps > 0
      ? timeline.fps
      : defaultFps;
  };

  // 再生の枠を置いた画面。sandbox で中が別のオリジンなので、画面のオリジンを決めずに送る
  const screen = globalThis.parent;

  /** @param {object} message */
  const send = (message) => {
    screen.postMessage(message, "*");
  };

  let last = { ms: -1, playing: false };
  /** @param {MotionPlayer} player */
  const sendPosition = (player) => {
    const ms = Math.round((player.frame / fps()) * msPerSecond);
    // frame が壊れていて NaN・負の数・Infinity になったときは送らない
    if (!Number.isFinite(ms) || ms < 0) {
      return;
    }
    if (ms !== last.ms || player.playing !== last.playing) {
      last = { ms, playing: player.playing };
      send({ type: "motion:position", ms, playing: player.playing });
    }
  };

  let watching = false;
  /** @param {MotionPlayer} player */
  const watch = (player) => {
    if (watching) {
      return;
    }
    watching = true;
    setInterval(() => {
      sendPosition(player);
    }, positionIntervalMs);
  };

  // 再生の部品が出るのを待ってから、その時刻へ移して再生する
  /**
   * @param {number} startMs
   * @param {number} tries
   */
  const start = (startMs, tries) => {
    const player = playerOf();
    if (player !== null) {
      player.seek(Math.round((startMs / msPerSecond) * fps()));
      player.play();
      send({ type: "motion:ready" });
      sendPosition(player);
      watch(player);
      return;
    }
    if (typeof Reflect.get(globalThis, "__motionBootError") === "string" || tries >= playerPollTries) {
      send({ type: "motion:failed" });
      return;
    }
    setTimeout(() => {
      start(startMs, tries + 1);
    }, playerPollMs);
  };

  const toggle = () => {
    const player = playerOf();
    if (player === null) {
      return;
    }
    if (player.playing) {
      player.pause();
    } else {
      player.play();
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
      start(data.startMs, 0);
    } else if (data.type === "motion:toggle") {
      toggle();
    }
  });

  send({ type: "motion:hello" });
})();
