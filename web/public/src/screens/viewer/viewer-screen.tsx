import { useParams } from "@tanstack/react-router";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { LoadError } from "./load-error";
import { MapViewer } from "./map-viewer";
import { PassphraseForm } from "./passphrase-form";
import { useViewerMap } from "./use-viewer-map";

// プロジェクトの公開ページ（設計書「公開ページ（トップ・合言葉・動画とマップ）」）。判断は use-viewer-map.ts にあり、ここは見せるだけ
export function ViewerScreen() {
  const { slug } = useParams({ from: "/p/$slug/" });
  const { view, submit, retry } = useViewerMap(slug);

  if (view.kind === "passphrase") {
    return <PassphraseForm message={view.message} pending={view.pending} onSubmit={submit} />;
  }
  if (view.kind === "loading") {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-10 w-64" />
        <Skeleton className="aspect-video w-full desktop:w-2/3" />
      </div>
    );
  }
  if (view.kind === "error") {
    return <LoadError text={view.text} onRetry={retry} />;
  }
  return <MapViewer slug={slug} map={view.map} />;
}
