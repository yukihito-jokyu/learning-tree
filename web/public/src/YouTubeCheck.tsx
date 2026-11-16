// 手元の試験：CSP の下で YouTube の埋め込みが読めて、seekTo・getCurrentTime が動くかを /pub/__report に送る。
import { useEffect, useState } from "react";

declare global {
  interface Window {
    onYouTubeIframeAPIReady?: () => void;
  }
}

const report = (o: unknown) =>
  fetch("/pub/__report", { method: "POST", body: JSON.stringify(o) }).catch(() => undefined);

export function YouTubeCheck() {
  const [log, setLog] = useState<string[]>([]);
  useEffect(() => {
    const add = (o: Record<string, unknown>) => {
      setLog((l) => [...l, JSON.stringify(o)]);
      void report(o);
    };
    add({ step: "start", origin: location.origin });
    window.onYouTubeIframeAPIReady = () => {
      // YouTube の IFrame API はこの名前の関数を呼ぶ
      add({ step: "api-ready" });
      const p = new YT.Player("player", {
        width: 640,
        height: 360,
        videoId: "M7lc1UVf-VE",
        playerVars: { playsinline: 1, rel: 0, origin: location.origin },
        events: {
          onReady: () => {
            p.mute();
            p.seekTo(30, true);
            p.playVideo();
            setTimeout(() => add({ step: "done", current: p.getCurrentTime(), state: p.getPlayerState() }), 4000);
          },
          onError: (e) => add({ step: "error", code: e.data }),
        },
      });
    };
    const s = document.createElement("script");
    s.src = "https://www.youtube.com/iframe_api";
    s.addEventListener("error", () => add({ step: "api-load-error" }));
    document.head.appendChild(s);
    document.addEventListener("securitypolicyviolation", (e) =>
      add({ step: "csp-violation", directive: e.violatedDirective, blocked: e.blockedURI }),
    );
  }, []);
  return (
    <main className="page">
      <div id="player" />
      <pre>{log.join("\n")}</pre>
    </main>
  );
}
