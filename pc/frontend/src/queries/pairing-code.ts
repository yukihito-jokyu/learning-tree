import { useMutation } from "@tanstack/react-query";
import { PairingCodeService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// つなぎ込みのコードを作る（設計書の「つなぎ込みのコードを作る」）。コードは取り次ぎ役が持ち、中核は保存しないので、
// 取り直す読み取りは無い。作り直すと前のコードは取り次ぎ役で無効になる
export function useCreatePairingCodeMutation() {
  return useMutation({
    mutationFn: async () => {
      const res = await PairingCodeService.Create();
      if (res === null) {
        throw new Error("つなぎ込みのコードの答えが空でした");
      }
      return res;
    },
  });
}
