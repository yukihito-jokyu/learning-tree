import type { Ref } from "react";
import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";

type StatusBadgeProps = {
  done: boolean;
  doneLabel: string;
  notDoneLabel: string;
};

// 済んだかどうかの札。色だけに頼らず、印と文字でも示す。文は作成の AI の接続の札（「つながっている」）にそろえる
function StatusBadge({ done, doneLabel, notDoneLabel }: StatusBadgeProps) {
  return done ? (
    <Badge kind="success">
      <CheckIcon />
      {doneLabel}
    </Badge>
  ) : (
    <Badge kind="default">
      <CircleAlertIcon />
      {notDoneLabel}
    </Badge>
  );
}

type YouTubeClientRowProps = {
  clientSaved: boolean;
  saving: boolean;
  onPick: () => void;
};

// OAuth クライアントの行。作成の AI の行と同じく、札・説明・ボタンを横に並べ、狭いときは折り返す
export function YouTubeClientRow({ clientSaved, saving, onPick }: YouTubeClientRowProps) {
  return (
    <div className="flex flex-col gap-3">
      <h3 className="text-body font-bold">OAuth クライアント</h3>
      <div className="flex flex-wrap items-center gap-3">
        <output className="flex min-w-0 flex-1 flex-wrap items-center gap-3">
          <StatusBadge done={clientSaved} doneLabel="選んである" notDoneLabel="選んでいない" />
          <span className="min-w-0 flex-1 text-label text-muted-foreground">
            Google Cloud で作った、デスクトップアプリの種類の OAuth クライアントの JSON です。
          </span>
        </output>
        <Button variant="outline" pending={saving} aria-label="OAuth クライアントの JSON を選ぶ" onClick={onPick}>
          JSON を選ぶ
        </Button>
      </div>
    </div>
  );
}

type YouTubeAccountRowProps = {
  connected: boolean;
  channelTitle: string;
  connectButtonRef: Ref<HTMLButtonElement>;
  onConnect: () => void;
  onDisconnect: () => void;
};

// アカウントの行。つないでいれば「つなぎ直す」と「外す」、つないでいなければ「つなぐ」を出す。
// 「つなぐ」と「つなぎ直す」は同じボタンにし、つないだ後もフォーカスが同じ所に残るようにする
export function YouTubeAccountRow({
  connected,
  channelTitle,
  connectButtonRef,
  onConnect,
  onDisconnect,
}: YouTubeAccountRowProps) {
  return (
    <div className="flex flex-col gap-3 border-t border-border pt-4">
      <h3 className="text-body font-bold">アカウント</h3>
      <div className="flex flex-wrap items-center gap-3">
        <output className="flex min-w-0 flex-1 flex-wrap items-center gap-3">
          <StatusBadge done={connected} doneLabel="つながっている" notDoneLabel="つながっていない" />
          <span className="min-w-0 flex-1 text-label text-muted-foreground">
            {connected
              ? `「${channelTitle}」のチャンネルに上げます。`
              : "つなぐと、ブラウザーで Google のアカウントを選んで許可します。"}
          </span>
        </output>
        <Button
          ref={connectButtonRef}
          variant="outline"
          aria-label={connected ? "YouTube のアカウントをつなぎ直す" : "YouTube のアカウントをつなぐ"}
          onClick={onConnect}
        >
          {connected ? "つなぎ直す" : "つなぐ"}
        </Button>
        {connected ? (
          <Button
            variant="outline"
            className="text-destructive"
            aria-label="YouTube のアカウントを外す"
            onClick={onDisconnect}
          >
            外す
          </Button>
        ) : null}
      </div>
    </div>
  );
}
