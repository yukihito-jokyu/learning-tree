import { useId } from "react";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { Radio } from "@learning-tree/ui/components/radio";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

type PublishScopeFieldProps = {
  projectId: string;
  scope: string;
  onScopeChange: (scope: string) => void;
  // プロジェクトの元の動画
  rootVideos: VideoResponse[];
  roots: string[];
  onToggleRoot: (videoId: string) => void;
  rootsError: string | undefined;
  // 完了した動画の本数（「すべての動画(N本)」）
  readyCount: number;
};

// 載せる範囲の欄。「選んだ元の動画と、その派生だけ」では元の動画を選ぶ一覧を出す（デザインの Publish.dc.html）
export function PublishScopeField({
  projectId,
  scope,
  onScopeChange,
  rootVideos,
  roots,
  onToggleRoot,
  rootsError,
  readyCount,
}: PublishScopeFieldProps) {
  const rootsErrorId = useId();
  return (
    <div className="flex flex-col">
      <Radio
        legend="載せる範囲"
        name={`publish-scope-${projectId}`}
        options={[
          { value: "all", label: `すべての動画(${readyCount}本)` },
          { value: "selected", label: "選んだ元の動画と、その派生だけ" },
        ]}
        value={scope}
        onValueChange={onScopeChange}
      />
      {scope === "selected" ? (
        <fieldset
          className="ml-8 flex min-w-0 flex-col"
          aria-describedby={rootsError === undefined ? undefined : rootsErrorId}
        >
          <legend className="sr-only">載せる元の動画</legend>
          {rootVideos.map((video) => (
            <label key={video.id} className="flex min-h-10 w-fit items-center gap-3 text-label">
              <input
                type="checkbox"
                className="size-5 shrink-0 accent-primary"
                checked={roots.includes(video.id)}
                onChange={() => {
                  onToggleRoot(video.id);
                }}
              />
              {video.title}
            </label>
          ))}
        </fieldset>
      ) : null}
      {rootsError === undefined ? null : <FieldError id={rootsErrorId} message={rootsError} />}
    </div>
  );
}
