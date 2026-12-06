import { useEffect } from "react";
import type { QueryKey } from "@tanstack/react-query";
import { useQueryClient } from "@tanstack/react-query";
import { Events } from "@wailsio/runtime";

// 中核から画面への知らせ（設計書の「中核から画面への知らせ」）の名前と、受けたら取り直すキー。
// キーは各集約の queries の all（[集約]）にそろえる。名前は中核の notifier.go と同じにする
const refetchKeys: Record<string, QueryKey> = {
  queue_changed: ["request"],
  map_changed: ["video"],
  connection_changed: ["agent-connection"],
  publication_changed: ["publication"],
};

// 知らせを受けたら、対応する表示を取り直す。同じ知らせが2回届いても、取り直すだけで結果は同じになる。
// 表に無い名前は受けないので、知らない知らせは無視される
export function useNotifications(): void {
  const queryClient = useQueryClient();

  useEffect(() => {
    const offs = Object.entries(refetchKeys).map(([name, queryKey]) =>
      Events.On(name, () => {
        void queryClient.invalidateQueries({ queryKey });
      }),
    );
    return () => {
      for (const off of offs) {
        off();
      }
    };
  }, [queryClient]);
}
