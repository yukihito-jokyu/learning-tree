import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { TextArea } from "@learning-tree/ui/components/text-area";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { useVideoInstructFix } from "./use-video-instruct-fix";
import { VideoModelField } from "./video-model-field";

type InstructFixSectionProps = {
  projectId: string;
  video: VideoResponse;
  settings: readonly AppSettingResponse[];
  connections: readonly AgentConnectionResponse[];
  // 保存している間は頼めない
  saving: boolean;
  // 場面の欄で直した文を保存していないか
  unsaved: boolean;
  onRequested: () => void;
};

// 直したいことを書いて頼む欄（ui.md の「手直し（PCアプリ）」の「直したいことの入力」「頼む」と、その横のモデルの選択）。
// 初めの選択を読み込んだ設定で決めるので、設定を読み込んでから置く。保存の form の中に置くが、頼むは送信のボタンにしない
// （欄で Enter を押しても保存しか送らない）。判断は use-video-instruct-fix.ts
function InstructFixSection({
  projectId,
  video,
  settings,
  connections,
  saving,
  unsaved,
  onRequested,
}: InstructFixSectionProps) {
  const {
    instruction,
    changeInstruction,
    agentLabel,
    modelChoices,
    model,
    changeModel,
    instructionRef,
    modelRef,
    instructionError,
    modelError,
    bannerText,
    blockedText,
    pending,
    submit,
  } = useVideoInstructFix({ projectId, video, settings, connections, unsaved, onRequested });
  return (
    <section aria-labelledby="instruct-fix-heading" className="flex flex-col gap-3 border-t border-border pt-4">
      <div className="flex flex-col gap-1">
        <h3 id="instruct-fix-heading" className="text-body font-bold">
          直したいことを書いて頼む
        </h3>
        <p className="text-caption text-muted-foreground">
          {agentLabel}が動画を直します。作成キューに入り、終わると動画が変わります。
        </p>
      </div>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <TextArea
        ref={instructionRef}
        label="直したいこと"
        value={instruction}
        error={instructionError}
        placeholder="例：2つ目の場面の図を大きくし、説明を短くしてください。"
        onChange={(event) => {
          changeInstruction(event.target.value);
        }}
      />
      <div className="flex items-end gap-3">
        <div className="min-w-0 flex-1">
          <VideoModelField
            ref={modelRef}
            choices={modelChoices}
            value={model}
            error={modelError}
            onChange={changeModel}
          />
        </div>
        <Button
          variant="outline"
          pending={pending}
          disabled={saving || blockedText !== null}
          aria-describedby={blockedText === null ? undefined : "instruct-fix-blocked"}
          onClick={() => {
            void submit();
          }}
        >
          頼む
        </Button>
      </div>
      {blockedText === null ? null : (
        <p id="instruct-fix-blocked" className="text-caption text-muted-foreground">
          {blockedText}
        </p>
      )}
    </section>
  );
}

// 頼む欄の場所。設定と作成の AI とのつながりを読み込むまでは待ちの形を、設定を読めなければ誤りを出す
export function InstructFixPlace(props: Omit<InstructFixSectionProps, "settings" | "connections">) {
  const settings = useQuery(appSettingListQueryOptions());
  // モデルの選択肢に使う。読めなければ一覧が空のときと同じに扱う（指定しないと設定の既定だけを出す）
  const connections = useQuery(agentConnectionListQueryOptions());
  if (settings.isError) {
    return (
      <Banner kind="destructive" title="設定を読み込めませんでした。" description="閉じて、開き直してください。" />
    );
  }
  if (settings.isPending || connections.isPending) {
    return <Skeleton className="h-32 w-full" />;
  }
  return <InstructFixSection {...props} settings={settings.data} connections={connections.data ?? []} />;
}
