import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { deviceQueryOptions } from "../../queries/device";
import { DevicePairForm } from "./device-pair-form";
import { DevicePairedNote } from "./device-paired-note";
import { DeviceUnpairBanner, DeviceUnpairDialog } from "./device-unpair-parts";
import { useDeviceUnpair } from "./use-device-unpair";

const headingId = "settings-pc";

// 設定の「PC」の区画（デザインの PhoneRequest2.dc.html の設定）。つないでいなければコードを入れる欄と「つなぐ」、
// つないであればそのことと「このスマホを外す」を示す。外した結果の帯は、つなぐフォームに替わった後も区画の上に残す
export function PcSection() {
  const device = useQuery(deviceQueryOptions());
  const { confirming, openConfirm, cancel, unpair, pending, banner, headingRef } = useDeviceUnpair();
  const paired = device.data?.paired === true;
  // 「PCの一覧からも外してください」は、つなぎ直したら消す
  const shownBanner = banner?.kind === "warning" && paired ? undefined : banner;

  const body = () => {
    if (device.isPending) {
      return <Skeleton className="h-24 w-full" />;
    }
    if (device.isError) {
      const text = errorMessage(device.error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => void device.refetch()}
        />
      );
    }
    return paired ? <DevicePairedNote onUnpair={openConfirm} /> : <DevicePairForm />;
  };

  return (
    <section aria-labelledby={headingId} className="flex flex-col gap-3 rounded-lg border border-border bg-card p-4">
      <h2 id={headingId} ref={headingRef} tabIndex={-1} className="text-subheading outline-none">
        PC
      </h2>
      <DeviceUnpairBanner banner={shownBanner} />
      {body()}
      <DeviceUnpairDialog
        open={confirming}
        pending={pending}
        onConfirm={() => {
          void unpair();
        }}
        onCancel={cancel}
      />
    </section>
  );
}
