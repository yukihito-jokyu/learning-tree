import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import type { UnpairBanner } from "./use-device-unpair";

type DeviceUnpairDialogProps = {
  open: boolean;
  pending: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

// 「このスマホを外す」の確かめの窓。文はデザインの PhoneRequest2.dc.html の窓のまま
export function DeviceUnpairDialog({ open, pending, onConfirm, onCancel }: DeviceUnpairDialogProps) {
  return (
    <Dialog
      open={open}
      title="このスマホを外しますか"
      confirmLabel="外す"
      confirmVariant="destructive"
      pending={pending}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      外すと、このスマホから依頼を送れなくなります。もう一度つなぐには、PCに出るコードが必要です。
    </Dialog>
  );
}

// 外した結果の帯（PC の一覧からも外すよう示すか、外せなかった誤り）。無ければ何も出さない
export function DeviceUnpairBanner({ banner }: { banner: UnpairBanner | undefined }) {
  return banner === undefined ? null : (
    <Banner kind={banner.kind} title={banner.title} description={banner.description} />
  );
}
