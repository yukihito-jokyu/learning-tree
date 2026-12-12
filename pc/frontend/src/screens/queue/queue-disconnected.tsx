import { Banner } from "@learning-tree/ui/components/banner";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useQueueDisconnected } from "./use-queue-disconnected";

type QueueDisconnectedBannersProps = {
  requests: readonly RequestResponse[];
};

// 見出しの下の、つながっていない作成の AI ごとの注意の帯（デザインの Queue.dc.html の注意の帯）。判断は use-queue-disconnected.ts
export function QueueDisconnectedBanners({ requests }: QueueDisconnectedBannersProps) {
  const banners = useQueueDisconnected(requests);
  return banners.map((b) => <Banner key={b.agent} kind="warning" title={b.title} description={b.description} />);
}
