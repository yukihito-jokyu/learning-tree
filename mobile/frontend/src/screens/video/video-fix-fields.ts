import type {
  VideoEditRequest,
  VideoFixContentResponse,
  VideoFixElementResponse,
  VideoFixSceneResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// 手直しの画面の、PC から読んだ中身と直した文から、場面の欄と送る直しを作る（判断は use-video-fix.ts。PC の画面の use-video-fix.ts と同じ形）

// 直した文を空にしたときに、その欄の下に出す文（ui.md の「手直し（PCアプリ）」の「直した文は空にできない」。PC の画面と同じ文）
export const emptyRuleText = "空にはできません。1文字以上入れてください。";
// ナレーションを直した場面に出す文（ui.md の「手直し（PCアプリ）」の表示状態）
export const remakeVoiceText = "保存すると声を作り直します";

// 1つの欄。key は直した文を持つ名前（場面と種類と要素の ID。要素の ID は文のハッシュを含むので、文が変われば別の欄になる）
export type FixField = {
  key: string;
  label: string;
  // 複数行で直すか（コードとナレーション）
  multiline: boolean;
  // 等幅の字で見せるか（コード）
  code: boolean;
  value: string;
  error: string | undefined;
};

export type FixScene = {
  sceneId: string;
  label: string;
  // ナレーションの文を直したか（「保存すると声を作り直します」を出す）
  remakesVoice: boolean;
  fields: FixField[];
};

type Target = VideoEditRequest["target"];

const kindLabels: Record<string, string> = { text: "文字", code: "コード", narration: "ナレーション" };

function fieldKey(sceneId: string, target: Target, elementId: string): string {
  return `${sceneId}\u0000${target}\u0000${elementId}`;
}

// 場面の欄を、文字（コードを含む）・ナレーションの順に並べる
function sceneElements(scene: VideoFixSceneResponse): Array<{ target: Target; element: VideoFixElementResponse }> {
  return [
    ...(scene.texts ?? []).map((element) => ({ target: "text" as const, element })),
    ...(scene.narrations ?? []).map((element) => ({ target: "narration" as const, element })),
  ];
}

// fieldValue は、欄に入れた文を直した文にする。ナレーションは文の区切りを変えないよう改行を除く（PC の欄は1行なので改行を入れられない）
export function fieldValue(key: string, value: string): string {
  return key.split("\u0000")[1] === "narration" ? value.replaceAll(/[\r\n]/gu, "") : value;
}

// fixScenes は、読んだ中身と直した文（drafts）から場面の欄を作る。空にした欄には誤りの文を付ける
export function fixScenes(
  content: VideoFixContentResponse | null | undefined,
  drafts: Record<string, string>,
): FixScene[] {
  return (content?.scenes ?? []).map((scene, sceneIndex) => {
    const counts: Record<string, number> = {};
    let remakesVoice = false;
    const fields = sceneElements(scene).map(({ target, element }) => {
      const key = fieldKey(scene.sceneId, target, element.elementId);
      const value = drafts[key] ?? element.value;
      const changed = value !== element.value;
      if (changed && target === "narration") {
        remakesVoice = true;
      }
      counts[element.kind] = (counts[element.kind] ?? 0) + 1;
      return {
        key,
        label: `${kindLabels[element.kind] ?? element.kind} ${String(counts[element.kind])}`,
        // スマホは幅が狭いので、ナレーションの文も複数行で直す（PC はコードだけ）
        multiline: element.kind !== "text",
        code: element.kind === "code",
        value,
        error: changed && value.trim() === "" ? emptyRuleText : undefined,
      };
    });
    return { sceneId: scene.sceneId, label: `場面 ${String(sceneIndex + 1)}`, remakesVoice, fields };
  });
}

// fixEdits は、読んだ中身と直した文から、元と違う欄だけの直しを作る
export function fixEdits(
  content: VideoFixContentResponse | null | undefined,
  drafts: Record<string, string>,
): VideoEditRequest[] {
  return (content?.scenes ?? []).flatMap((scene) =>
    sceneElements(scene).flatMap(({ target, element }) => {
      const value = drafts[fieldKey(scene.sceneId, target, element.elementId)];
      return value === undefined || value === element.value
        ? []
        : [{ sceneId: scene.sceneId, target, elementId: element.elementId, value }];
    }),
  );
}
