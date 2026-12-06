import type { LucideProps } from "lucide-react";
import { Clock } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function ClockIcon(props: LucideProps) {
  return <Clock size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
