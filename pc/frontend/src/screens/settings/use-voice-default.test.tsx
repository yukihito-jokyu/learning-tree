import { useQuery } from "@tanstack/react-query";
import { act, cleanup, render, renderHook, screen, waitFor } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { voicePageQueryOptions } from "../../queries/voice";
import {
  answerVoicePage,
  appError,
  calls,
  currentSpeaker,
  holdUpdate,
  otherSpeaker,
  queryWrapper,
  resetFakes,
  shownToasts,
  url,
  voicePage,
} from "./settings-fakes";
import { useVoiceSelection } from "./use-voice-selection";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./settings-fakes")).fakeVoiceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

describe("useVoiceDefault の保存", () => {
  it("声の「既定にする」で、今のエンジンとその声を保存する", async () => {
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(voicePage()), { wrapper });

    act(() => {
      result.current.makeDefault("calm");
    });
    await waitFor(() => {
      expect(shownToasts).toEqual(["既定の声を calm にしました"]);
    });
    expect(calls).toEqual([
      {
        op: "Save",
        request: { selection: { engine: "omnivoice", voice: "calm", speaker: currentSpeaker, voicevoxUrl: url } },
      },
    ]);
  });

  it("VOICEVOX を選んでいるときの「既定にする」は、VoxCPM2 で保存する", async () => {
    const { wrapper } = queryWrapper();
    const voicevox = voicePage({
      selection: { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url },
    });
    const { result } = renderHook(() => useVoiceSelection(voicevox), { wrapper });

    act(() => {
      result.current.makeDefault("my-voice");
    });
    await waitFor(() => {
      expect(calls).toEqual([
        {
          op: "Save",
          request: { selection: { engine: "voxcpm2", voice: "my-voice", speaker: otherSpeaker, voicevoxUrl: url } },
        },
      ]);
    });
  });
});

// 「既定にする」の前後のフォーカスを見るため、声の画面の値を読み、フックの一覧と「既定にする」だけを置く部品。
// 画面と同じく、既定の声には「既定にする」を出さない
function DefaultList({ page: current }: { page: VoicePageResponse }) {
  const { listRef, makeDefault, voices } = useVoiceSelection(current);
  return createElement(
    "ul",
    { ref: listRef, tabIndex: -1, "aria-label": "一覧" },
    (voices ?? []).map((voice) =>
      createElement(
        "li",
        { key: voice.name },
        voice.isDefault
          ? null
          : createElement(
              "button",
              {
                type: "button",
                "data-voice": voice.name,
                onClick: () => {
                  makeDefault(voice.name);
                },
              },
              `${voice.name}を既定にする`,
            ),
      ),
    ),
  );
}

function DefaultProbe() {
  const { data } = useQuery(voicePageQueryOptions());
  return data === undefined ? null : createElement(DefaultList, { page: data });
}

describe("useVoiceDefault のフォーカス", () => {
  const cases: Array<{ name: string; succeed: boolean; want: () => HTMLElement }> = [
    {
      name: "保存できたら、押したボタンが消えるので一覧へ移す",
      succeed: true,
      want: () => screen.getByRole("list", { name: "一覧" }),
    },
    {
      name: "保存できなかったら、残った押したボタンへ戻す",
      succeed: false,
      want: () => screen.getByRole("button", { name: "calmを既定にする" }),
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerVoicePage(voicePage());
      // 答えを止めておき、送っている間のフォーカスを見てから返す
      const release = holdUpdate(tt.succeed ? null : appError("SAVE_FAILED"));
      const { wrapper } = queryWrapper();
      render(createElement(DefaultProbe), { wrapper });
      const button = await screen.findByRole("button", { name: "calmを既定にする" });

      button.focus();
      act(() => {
        button.click();
      });
      // 送っている間は押したボタンを残し、フォーカスは body に落ちない
      await waitFor(() => {
        expect(calls).toHaveLength(1);
      });
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "calmを既定にする" }));

      await act(async () => {
        if (tt.succeed) {
          // 中核は保存した後の値を返す
          answerVoicePage(
            voicePage({ selection: { engine: "omnivoice", voice: "calm", speaker: currentSpeaker, voicevoxUrl: url } }),
          );
        }
        release();
        await Promise.resolve();
      });
      await waitFor(() => {
        expect(document.activeElement).toBe(tt.want());
      });
      expect(document.activeElement).not.toBe(document.body);
    });
  }
});
