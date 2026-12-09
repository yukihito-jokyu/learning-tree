import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { projectDeletePreviewQueryOptions, useDeleteProjectMutation } from "../../queries/project";

// 待ち・作成中・取り消し中の依頼があって削除を断られたとき（STATE_CONFLICT）の文（ui.md の「プロジェクト一覧・プロジェクトを作る」）。
// 読み直しても依頼は残るので、共通の文ではなく、理由と次の一手を示す
const activeRequestMessage: ErrorText = {
  title: "作成キューに待ちか作成中の依頼があるので削除できません。",
  description: "依頼が終わるか取り消してから、もう一度お試しください。",
};

// 断られたときだけ出る要素の ref に渡し、確かめの中の最初のボタン（やめる）へフォーカスを移す。
// 押した「削除する」が押せなくなるとフォーカスが外れるため。React は DOM を書き換えた後（「やめる」の disabled が外れた後）に ref をつなぐ。
// フックの外に置いて同じ関数のままにし、描き直すたびにフォーカスを奪わないようにする
const focusFirstButton = (node: HTMLDivElement | null) => {
  node?.closest("dialog")?.querySelector("button")?.focus();
};

// 削除の確かめの判断。先に一緒に消える本数を数え、「削除する」で同じ ID のプロジェクトを削除し、消せたか削除中にしたら知らせて onDeleted を呼ぶ。
// 失敗は閉じずに Banner で出す。依頼があって断られたら、もう一度押しても同じなので「削除する」を押せなくし、フォーカスを「やめる」へ移す
export function useProjectDelete(project: ProjectResponse, onDeleted: () => void) {
  const preview = useQuery(projectDeletePreviewQueryOptions(project.id));
  const mutation = useDeleteProjectMutation();

  const failure = mutation.error ?? preview.error;
  const blocked = errorCode(mutation.error) === "STATE_CONFLICT";

  const confirm = () => {
    mutation.mutate(
      { projectId: project.id },
      {
        // 公開中だったときは、YouTube の動画を非公開にし終えるまで削除中にして一覧から隠す（ui.md の「プロジェクト一覧・
        // プロジェクトを作る」。人が決めた（2026-12-09、#259 の質問で答えた））ので、まだ消えていないことを知らせる
        onSuccess: (response) => {
          showToast({
            message:
              response?.deleting === true
                ? `「${project.name}」を削除しています。YouTube の動画を非公開にし終えたら消えます`
                : `「${project.name}」を削除しました`,
          });
          onDeleted();
        },
      },
    );
  };

  const banner = () => {
    if (failure === null) {
      return null;
    }
    return blocked ? activeRequestMessage : errorMessage(failure);
  };

  return {
    // 一緒に消える本数を数えている間
    counting: preview.isPending,
    // 一緒に消える本数。数えている間と、数えられなかったときは undefined
    counts: preview.error === null ? preview.data : undefined,
    // Banner に出す誤り。無ければ null
    bannerText: banner(),
    blocked,
    // 断られたときに Banner の ref に渡す
    focusFirstButton,
    confirm,
    pending: mutation.isPending,
    confirmDisabled: preview.data === undefined || blocked,
  };
}
