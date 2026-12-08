import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { errorMessage } from "../../error-messages";
import { youTubeAccountQueryOptions } from "../../queries/youtube-account";
import { SettingsPanel } from "./settings-panel";
import { useYouTubeAccount } from "./use-youtube-account";
import { YouTubeAccountRow, YouTubeClientRow } from "./youtube-account-rows";

// 設定の YouTube の区画（ui.md の「設定」の YouTubeのアカウント、設計書の「YouTubeのアカウントをつなぐ」）。
// デザインに YouTube の区画は無いので、作成の AI の区画と同じ形（見出しごとに札・説明・ボタンを横に並べる）にし、
// 許可を待つ間は、スマホをつなぐのと同じく待っていることと「やめる」を出す窓にする。判断は use-youtube-account.ts
export function YouTubeAccountField() {
  const { data, error } = useQuery(youTubeAccountQueryOptions());
  const {
    banner,
    pickClient,
    savingClient,
    connect,
    waiting,
    cancelConnect,
    connectButtonRef,
    confirmingDisconnect,
    openDisconnect,
    closeDisconnect,
    disconnect,
    disconnecting,
  } = useYouTubeAccount();

  const body = () => {
    if (error !== null) {
      const text = errorMessage(error);
      return <Banner kind="destructive" title={text.title} description={text.description} />;
    }
    if (data === undefined) {
      return <Skeleton className="h-32 w-full rounded-md" />;
    }
    return (
      <>
        {banner === null ? null : <Banner kind={banner.kind} title={banner.title} description={banner.description} />}
        <YouTubeClientRow
          clientSaved={data.clientSaved}
          saving={savingClient}
          onPick={() => {
            void pickClient();
          }}
        />
        <YouTubeAccountRow
          connected={data.connected}
          channelTitle={data.channelTitle}
          connectButtonRef={connectButtonRef}
          onConnect={() => {
            void connect();
          }}
          onDisconnect={openDisconnect}
        />
      </>
    );
  };

  return (
    <SettingsPanel headingId="youtube-account-heading" title="YouTube">
      <p className="text-label text-muted-foreground">
        公開と反映のときに、動画をあなたの YouTube のチャンネルへ限定公開で上げます。
      </p>
      {body()}
      <Dialog open={waiting} title="ブラウザーで許可してください" onCancel={cancelConnect}>
        <div className="flex flex-col gap-3">
          <ol className="flex list-decimal flex-col gap-1.5 pl-5">
            <li>開いたブラウザーで、Google のアカウントを選びます。</li>
            <li>動画を上げる許可と、動画を管理する許可を、どちらも許可します。</li>
          </ol>
          <p className="flex items-center gap-2 text-label">
            <LoaderCircleIcon className="size-4.5 motion-safe:animate-spin" />
            ブラウザーからの答えを待っています。
          </p>
        </div>
      </Dialog>
      <Dialog
        open={confirmingDisconnect}
        title="YouTube のアカウントを外しますか"
        confirmLabel="外す"
        confirmVariant="destructive"
        pending={disconnecting}
        onConfirm={() => {
          void disconnect();
        }}
        onCancel={closeDisconnect}
      >
        外すと、公開と反映で動画を上げられなくなります。上げた動画は YouTube に残ります。
      </Dialog>
    </SettingsPanel>
  );
}
