import { useQuery } from "@tanstack/react-query";
import type {
  VoicePageResponse,
  VoiceSelection,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { voicePageQueryOptions } from "../../queries/voice";

export type VoiceChoice = { value: string; label: string };

// 録音から作れるエンジンと、画面に出す名前（設定 › 声の画面と同じ名前）
const cloneEngines = [
  { engine: "voxcpm2", label: "VoxCPM2" },
  { engine: "omnivoice", label: "OmniVoice" },
] as const;

function engineLabel(engine: string): string {
  return cloneEngines.find((e) => e.engine === engine)?.label ?? engine;
}

function speakerLabel(name: string, style: string): string {
  return `VOICEVOX：${name}(${style})`;
}

function cloneLabel(engine: string, voice: string): string {
  return `${engineLabel(engine)}：${voice === "" ? "モデルの声" : voice}`;
}

// 既定の声を、選ぶ欄に出す文にする。VOICEVOX の話者は ENGINE が答えれば名前で、答えなければ ID で示す
function selectionLabel(selection: VoiceSelection, page: VoicePageResponse): string {
  if (selection.engine !== "voicevox") {
    return cloneLabel(selection.engine, selection.voice);
  }
  const speaker = page.voicevoxSpeakers?.find((s) => s.id === selection.speaker);
  return speaker === undefined ? `VOICEVOX：話者 ${selection.speaker}` : speakerLabel(speaker.name, speaker.style);
}

function selectionRef(selection: VoiceSelection): string {
  return selection.engine === "voicevox" ? `voicevox:${selection.speaker}` : `${selection.engine}:${selection.voice}`;
}

// 既定の声のほかに選べる声。準備のできた録音から作れるエンジン（入っていてモデルがある）ごとのモデルの声と登録した声、
// VOICEVOX ENGINE が答えた話者を、この順に並べる。値は声の参照（中核の voice）
function otherChoices(page: VoicePageResponse): VoiceChoice[] {
  const engines = page.engines ?? [];
  const ready = cloneEngines.filter((c) => engines.some((e) => e.engine === c.engine && e.installed && e.model));
  // 名前の空はモデルの声
  const names = ["", ...(page.voices ?? []).map((v) => v.name)];
  const clones = ready.flatMap(({ engine }) =>
    names.map((name) => ({ value: `${engine}:${name}`, label: cloneLabel(engine, name) })),
  );
  const speakers = (page.voicevoxSpeakers ?? []).map((s) => ({
    value: `voicevox:${s.id}`,
    label: speakerLabel(s.name, s.style),
  }));
  return [...clones, ...speakers];
}

function choicesOf(page: ReturnType<typeof useQuery<VoicePageResponse>>): VoiceChoice[] {
  if (page.isPending) {
    return [{ value: "", label: "既定の声（ほかの声を読み込んでいます）" }];
  }
  if (page.isError) {
    return [{ value: "", label: "既定の声（ほかの声を読み込めませんでした）" }];
  }
  const defaultRef = selectionRef(page.data.selection);
  return [
    { value: "", label: `既定の声（${selectionLabel(page.data.selection, page.data)}）` },
    ...otherChoices(page.data).filter((c) => c.value !== defaultRef),
  ];
}

// プロジェクトを作るモーダルの声の選択肢（ui.md「声（初めは既定の声）を選ぶ」）。声の画面の値（VoiceService.Page）から作る。
// 先頭は既定の声で、値は空（中核へは null を送り、中核が既定の声で作る）。読み込んでいる間と読み込めないときも、
// 既定の声だけは選べるようにして、作るのを止めない。既定の声と同じ参照は、ほかの声の中に重ねて出さない。
// 選んでいる声 value が一覧に無いとき（読み直した一覧から消えたとき）も、選んでいる値を消さないよう選択肢に残す
export function useProjectVoiceChoices(value: string): VoiceChoice[] {
  const page = useQuery(voicePageQueryOptions());

  const choices = choicesOf(page);
  if (value !== "" && !choices.some((c) => c.value === value)) {
    choices.push({ value, label: "選んでいる声" });
  }
  return choices;
}
