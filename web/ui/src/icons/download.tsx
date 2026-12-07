import type { LucideProps } from "lucide-react";
import { Download } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function DownloadIcon(props: LucideProps) {
  return <Download size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
