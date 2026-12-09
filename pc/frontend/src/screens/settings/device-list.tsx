import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { errorMessage } from "../../error-messages";
import { deviceListQueryOptions } from "../../queries/device";
import { DeviceRenameDialog } from "./device-rename-dialog";
import { DeviceRow } from "./device-row";
import { PairingCodeField } from "./pairing-code-field";
import { useDeviceList } from "./use-device-list";

type DeviceListProps = {
  // 取り次ぎ役とつながっているか。「端末を追加する」に渡す
  connected: boolean;
};

// 設定の「スマホから頼む」のつないだスマホの一覧と「端末を追加する」（デザインの Settings.dc.html の並び）。行は device-row.tsx。
// 一覧を読めない間も「端末を追加する」は出す。外すのは確かめの窓の後。判断は use-device-list.ts
export function DeviceList({ connected }: DeviceListProps) {
  const { data, error } = useQuery(deviceListQueryOptions());
  const {
    banner,
    unpairing,
    openUnpair,
    closeUnpair,
    unpair,
    unpairPending,
    renaming,
    openRename,
    closeRename,
    listRef,
  } = useDeviceList();

  const list = () => {
    if (error !== null) {
      const text = errorMessage(error);
      return <Banner kind="destructive" title={text.title} description={text.description} />;
    }
    if (data === undefined) {
      return <Skeleton className="h-14 w-full rounded-md" />;
    }
    // 中核の空の一覧は null で届くことがある
    const items = data.items ?? [];
    return (
      <>
        {banner === null ? null : <Banner kind="destructive" title={banner.title} description={banner.description} />}
        {items.length === 0 ? <p className="text-label text-muted-foreground">つないでいる端末はありません。</p> : null}
        {/* 外した後にフォーカスを受けるので、行が無くても置く */}
        <ul ref={listRef} tabIndex={-1} aria-label="つないでいる端末" className="flex flex-col outline-none">
          {items.map((device) => (
            <DeviceRow key={device.id} device={device} onRename={openRename} onUnpair={openUnpair} />
          ))}
        </ul>
      </>
    );
  };

  return (
    <>
      {list()}
      <PairingCodeField connected={connected} />
      {renaming === null ? null : <DeviceRenameDialog key={renaming.id} device={renaming} onClose={closeRename} />}
      <Dialog
        open={unpairing !== null}
        title={`${unpairing?.name ?? "端末"}を外しますか`}
        confirmLabel="外す"
        confirmVariant="destructive"
        pending={unpairPending}
        onConfirm={() => {
          void unpair();
        }}
        onCancel={closeUnpair}
      >
        外すと、この端末からは依頼を送れなくなります。もう一度つなぐには、新しいコードが必要です。
      </Dialog>
    </>
  );
}
