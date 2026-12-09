import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { deviceQueryOptions } from "../../queries/device";
import { DevicePairForm } from "./device-pair-form";
import { DevicePairedNote } from "./device-paired-note";

const headingId = "settings-pc";

// 設定の「PC」の区画（デザインの PhoneRequest2.dc.html の設定）。つないでいなければコードを入れる欄と「つなぐ」、
// つないであればそのことを示す
export function PcSection() {
  const device = useQuery(deviceQueryOptions());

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
    return device.data?.paired === true ? <DevicePairedNote /> : <DevicePairForm />;
  };

  return (
    <section aria-labelledby={headingId} className="flex flex-col gap-3 rounded-lg border border-border bg-card p-4">
      <h2 id={headingId} className="text-subheading">
        PC
      </h2>
      {body()}
    </section>
  );
}
