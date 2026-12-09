import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  answerConnect,
  answerDisconnect,
  answerPicks,
  answerUpdate,
  appError,
  calls,
  holdConnect,
  queryWrapper,
  resetFakes,
  shownToasts,
} from "./settings-fakes";
import { previousRevokeFailedBanner, revokeFailedBanner, useYouTubeAccount } from "./use-youtube-account";
import type { YouTubeBanner } from "./use-youtube-account";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  YouTubeAccountService: (await import("./settings-fakes")).fakeYouTubeAccountService,
}));
vi.mock("@wailsio/runtime", async () => ({
  Dialogs: (await import("./settings-fakes")).fakeDialogs,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

type Account = ReturnType<typeof useYouTubeAccount>;

// フックの今の答えを外へ出し、「つなぐ」（外した後のフォーカスの行き先）と、ほかの所を置く
function renderAccount() {
  const latest: { current: Account | null } = { current: null };
  function Harness() {
    latest.current = useYouTubeAccount();
    const { connectButtonRef } = latest.current;
    return (
      <>
        <button type="button" ref={connectButtonRef}>
          つなぐ
        </button>
        <button type="button">外す</button>
      </>
    );
  }
  const { wrapper } = queryWrapper();
  render(<Harness />, { wrapper });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  return { hook };
}

const account = { clientSaved: true, connected: true, channelTitle: "学習チャンネル", previousRevokeFailed: false };

// 中核の誤りを区画の Banner に出した形
function failed(title: string, description: string): YouTubeBanner {
  return { kind: "destructive", title, description };
}

describe("useYouTubeAccount の OAuth クライアントの JSON を選ぶ", () => {
  const cases: Array<{
    name: string;
    pick: unknown;
    update?: unknown;
    wantCalls: unknown[];
    wantToasts: string[];
    wantBanner: YouTubeBanner | null;
  }> = [
    {
      name: "選んだ JSON を保存し、保存したと知らせる",
      pick: "/Users/me/client_secret.json",
      update: { clientSaved: true, connected: false, channelTitle: "" },
      wantCalls: [{ op: "OpenFile" }, { op: "SaveClient", request: { path: "/Users/me/client_secret.json" } }],
      wantToasts: ["OAuth クライアントを保存しました"],
      wantBanner: null,
    },
    {
      name: "窓を閉じたら何も送らない",
      pick: "",
      wantCalls: [{ op: "OpenFile" }],
      wantToasts: [],
      wantBanner: null,
    },
    {
      name: "形の違う JSON は CLIENT_MISSING の文を出す",
      pick: "/Users/me/web.json",
      update: appError("CLIENT_MISSING"),
      wantCalls: [{ op: "OpenFile" }, { op: "SaveClient", request: { path: "/Users/me/web.json" } }],
      wantToasts: [],
      wantBanner: failed(
        "この OAuth クライアントは使えません。",
        "Google Cloud でデスクトップアプリの種類の OAuth クライアントを作り、その JSON を選んでください。",
      ),
    },
  ];
  for (const tt of cases) {
    it(tt.name, async () => {
      answerPicks(tt.pick);
      answerUpdate(tt.update ?? null);
      const { hook } = renderAccount();

      await act(async () => {
        await hook().pickClient();
      });

      expect(calls).toEqual(tt.wantCalls);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().banner).toEqual(tt.wantBanner);
    });
  }
});

describe("useYouTubeAccount のつなぐ", () => {
  const cases: Array<{
    name: string;
    answer: unknown;
    cancel: boolean;
    wantCalls: unknown[];
    wantToasts: string[];
    wantBanner: YouTubeBanner | null;
  }> = [
    {
      name: "許可を得たらチャンネルの名前でつないだと知らせる",
      answer: account,
      cancel: false,
      wantCalls: [{ op: "Connect" }],
      wantToasts: ["「学習チャンネル」につなぎました"],
      wantBanner: null,
    },
    {
      name: "別のチャンネルにつなぎ直して前の許可を取り消せなければ、つないだと知らせ、注意の帯を出す",
      answer: { ...account, previousRevokeFailed: true },
      cancel: false,
      wantCalls: [{ op: "Connect" }],
      wantToasts: ["「学習チャンネル」につなぎました"],
      wantBanner: previousRevokeFailedBanner,
    },
    {
      name: "チャンネルの名前を使えなければ YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE の文を出す",
      answer: appError("YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE"),
      cancel: false,
      wantCalls: [{ op: "Connect" }],
      wantToasts: [],
      wantBanner: failed(
        "YouTube から受け取ったチャンネルを使えませんでした。",
        "チャンネルの名前が空でないか、100文字を超えていないかを YouTube で確かめて、もう一度つないでください。",
      ),
    },
    {
      name: "拒否されたら YOUTUBE_DENIED の文を出す",
      answer: appError("YOUTUBE_DENIED"),
      cancel: false,
      wantCalls: [{ op: "Connect" }],
      wantToasts: [],
      wantBanner: failed(
        "YouTube の操作を許可されませんでした。",
        "もう一度「つなぐ」を押し、ブラウザーで許可してください。",
      ),
    },
    {
      name: "「やめる」で呼び出しを取り消し、誤りを出さない",
      // 中核は答えを返さず、ブラウザーの許可を待ち続ける
      answer: "hold",
      cancel: true,
      wantCalls: [{ op: "Connect" }, { op: "CancelConnect" }],
      wantToasts: [],
      wantBanner: null,
    },
  ];
  for (const tt of cases) {
    it(tt.name, async () => {
      if (tt.answer === "hold") {
        holdConnect();
      } else {
        answerConnect(tt.answer);
      }
      const { hook } = renderAccount();

      let connecting: Promise<void> = Promise.resolve();
      act(() => {
        connecting = hook().connect();
      });
      expect(hook().waiting).toBe(true);

      await act(async () => {
        if (tt.cancel) {
          hook().cancelConnect();
        }
        await connecting;
      });

      expect(hook().waiting).toBe(false);
      expect(calls).toEqual(tt.wantCalls);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().banner).toEqual(tt.wantBanner);
    });
  }
});

describe("useYouTubeAccount の外す", () => {
  const cases: Array<{
    name: string;
    answer: unknown;
    wantToasts: string[];
    wantBanner: YouTubeBanner | null;
  }> = [
    {
      name: "Google に取り消しを送れたら外したと知らせる",
      answer: { revoked: true },
      wantToasts: ["YouTube のアカウントを外しました"],
      wantBanner: null,
    },
    {
      name: "Google に送れなかったら、サードパーティのアクセスからも外すよう示す",
      answer: { revoked: false },
      wantToasts: [],
      wantBanner: revokeFailedBanner,
    },
    {
      name: "外せなかったら誤りの文を出す",
      answer: appError("INTERNAL"),
      wantToasts: [],
      wantBanner: failed("読み込めませんでした。", "アプリを起動し直してください。"),
    },
  ];
  for (const tt of cases) {
    it(tt.name, async () => {
      answerDisconnect(tt.answer);
      const { hook } = renderAccount();
      act(() => {
        hook().openDisconnect();
      });
      screen.getByRole("button", { name: "外す" }).focus();

      await act(async () => {
        await hook().disconnect();
      });

      expect(calls).toEqual([{ op: "Disconnect" }]);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().banner).toEqual(tt.wantBanner);
      expect(hook().confirmingDisconnect).toBe(false);
      // 「外す」は無くなるので、フォーカスを「つなぐ」へ移す
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "つなぐ" }));
    });
  }
});
