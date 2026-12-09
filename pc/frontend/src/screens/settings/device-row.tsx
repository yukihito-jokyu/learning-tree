import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import type { DeviceResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { deviceMeta } from "./use-device-list";

type DeviceRowProps = {
  device: DeviceResponse;
  onRename: (device: DeviceResponse) => void;
  onUnpair: (device: DeviceResponse) => void;
};

// つないだスマホの一覧の1行（デザインの Settings.dc.html の行）。名前と2行目、「つながっています」の札、「外す」を並べ、
// ui.md の「名前を変える」を「外す」の前に足す（作業役の案（人の確認待ち、#76））。狭いときは折り返す
export function DeviceRow({ device, onRename, onUnpair }: DeviceRowProps) {
  return (
    <li className="flex min-h-14 flex-wrap items-center gap-3 border-t border-border py-2">
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-body font-bold">{device.name}</span>
        <span className="text-caption text-muted-foreground">{deviceMeta(device)}</span>
      </span>
      <Badge kind="success">
        <CheckIcon />
        つながっています
      </Badge>
      <Button
        variant="outline"
        aria-label={`${device.name}の名前を変える`}
        onClick={() => {
          onRename(device);
        }}
      >
        名前を変える
      </Button>
      <Button
        variant="outline"
        className="text-destructive"
        aria-label={`${device.name}を外す`}
        onClick={() => {
          onUnpair(device);
        }}
      >
        外す
      </Button>
    </li>
  );
}
