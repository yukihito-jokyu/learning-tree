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

export type VoiceChoices = {
  choices: VoiceChoice[];
  // ほかの声を読み込んでいる間に、欄の下に出す文。読み込んだ後は undefined
  loadingText: string | undefined;
  // ほかの声を読み込めなかったときに、欄の下に誤りとして出す文。読み込めたら undefined
  loadError: string | undefined;
  // 選んでいる声が、非営利の目的だけで使える VOICEVOX の話者か。欄の下に「営利の目的では使えません」と示す
  nonCommercial: boolean;
};

const defaultOnly: VoiceChoice[] = [{ value: "", label: "既定の声" }];

function choicesOf(page: ReturnType<typeof useQuery<VoicePageResponse>>): Omit<VoiceChoices, "nonCommercial"> {
  if (page.isPending) {
    return { choices: [...defaultOnly], loadingText: "ほかの声を読み込んでいます。", loadError: undefined };
  }
  if (page.isError) {
    return {
      choices: [...defaultOnly],
      loadingText: undefined,
      loadError: "ほかの声を読み込めませんでした。既定の声で作れます。開き直すと読み直します。",
    };
  }
  const defaultRef = selectionRef(page.data.selection);
  return {
    choices: [
      { value: "", label: `既定の声（${selectionLabel(page.data.selection, page.data)}）` },
      ...otherChoices(page.data).filter((c) => c.value !== defaultRef),
    ],
    loadingText: undefined,
    loadError: undefined,
  };
}

// 選んでいる声 value が、非営利の目的だけで使える VOICEVOX の話者か（設計書の「話者を選ぶ画面で『営利の目的では使えません』と示す」）。
// 値が空（既定の声）なら、既定の声の参照で見る。印は中核が付ける（VoiceService.Page の nonCommercial）
function nonCommercialOf(value: string, page: VoicePageResponse | undefined): boolean {
  if (page === undefined) {
    return false;
  }
  const ref = value === "" ? selectionRef(page.selection) : value;
  return (page.voicevoxSpeakers ?? []).some((s) => s.nonCommercial && `voicevox:${s.id}` === ref);
}

// プロジェクトを作るモーダルの声の選択肢（ui.md「声（初めは既定の声）を選ぶ」）。声の画面の値（VoiceService.Page）から作る。
// 先頭は既定の声で、値は空（中核へは null を送り、中核が既定の声で作る）。読み込んでいる間と読み込めないときも、
// 既定の声だけは選べるようにして、作るのを止めない。そのときの様子は選択肢の文に混ぜず、欄の下の文で示す（テンプレートの欄と同じ）。
// 既定の声と同じ参照は、ほかの声の中に重ねて出さない。
// 選んでいる声 value が一覧に無いとき（読み直した一覧から消えたとき）も、選んでいる値を消さないよう選択肢に残す
export function useProjectVoiceChoices(value: string): VoiceChoices {
  const page = useQuery(voicePageQueryOptions());

  const result = choicesOf(page);
  if (value !== "" && !result.choices.some((c) => c.value === value)) {
    result.choices.push({ value, label: "選んでいる声" });
  }
  return { ...result, nonCommercial: nonCommercialOf(value, page.data) };
}
