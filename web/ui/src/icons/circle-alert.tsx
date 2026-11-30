import type { LucideProps } from "lucide-react";
import { CircleAlert } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function CircleAlertIcon(props: LucideProps) {
  return <CircleAlert size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
