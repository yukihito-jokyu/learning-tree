import { DeviceService } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// 最初に開く画面。端末の保管にこのスマホの鍵があればプロジェクトの一覧、無ければ（読めないときも）PC とつなぐ設定にする
// （人が決めた（2026-12-09、PR #260 の質問で答えた））
export async function firstPath(): Promise<"/projects" | "/settings"> {
  try {
    const device = await DeviceService.Get();
    return device?.paired === true ? "/projects" : "/settings";
  } catch {
    return "/settings";
  }
}
