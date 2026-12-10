import type { MapVideo } from "../../schemas/map";
import { playTime } from "./play-time";
import { RowLink } from "./row-link";

type VideoListsProps = {
  slug: string;
  // 再生している動画から切り出した派生と、同じ親から切り出したほかの派生。どちらも切り出し点の早い順
  derived: MapVideo[];
  siblings: MapVideo[];
  // 再生している動画が派生なら、その親と切り出し点（元の動画のその時刻へ戻るため）
  parent: { video: MapVideo; atMs: number } | undefined;
};

function VideoRow({ slug, video }: { slug: string; video: MapVideo }) {
  return (
    <li>
      <RowLink
        to="/p/$slug"
        params={{ slug }}
        search={{ v: video.id, t: 0 }}
        label={video.title}
        description={`「${video.term ?? ""}」${playTime(video.cut_time_ms ?? 0)} から · ${playTime(video.duration_ms)}`}
      />
    </li>
  );
}

// 再生している動画のつながり（デザインの WebViewer の「この動画から切り出した派生」と WebPhone の「同じ元から切り出した動画」）。
// 設計書の項目の「派生と、同じ親から切り出したほかの派生（切り出し点の時刻の順）の一覧」で、PC の幅でも同じに出し、
// 派生を見ているときは「元の動画に戻る」を置く（人が決めた（2026-12-10、PR #267 の見直しの指摘7で答えた））
export function VideoLists({ slug, derived, siblings, parent }: VideoListsProps) {
  return (
    <aside aria-label="つながる動画" className="flex flex-col gap-5">
      <section className="flex flex-col gap-2">
        <h2 className="text-subheading">この動画から切り出した派生</h2>
        {derived.length === 0 ? (
          <p className="text-label text-muted-foreground">この動画から切り出した派生はまだありません。</p>
        ) : (
          <ul className="flex flex-col border-b border-border">
            {derived.map((video) => (
              <VideoRow key={video.id} slug={slug} video={video} />
            ))}
          </ul>
        )}
      </section>
      {siblings.length === 0 ? null : (
        <section className="flex flex-col gap-2">
          <h2 className="text-subheading">同じ元から切り出した動画</h2>
          <ul className="flex flex-col border-b border-border">
            {siblings.map((video) => (
              <VideoRow key={video.id} slug={slug} video={video} />
            ))}
          </ul>
        </section>
      )}
      {parent === undefined ? null : (
        <RowLink
          to="/p/$slug"
          params={{ slug }}
          search={{ v: parent.video.id, t: parent.atMs }}
          label="元の動画に戻る"
          description={`${parent.video.title}（${playTime(parent.atMs)} から）`}
          className="rounded-lg border border-border"
        />
      )}
    </aside>
  );
}
