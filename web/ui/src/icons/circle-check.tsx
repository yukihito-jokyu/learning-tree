import type { LucideProps } from "lucide-react";
import { CircleCheck } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function CircleCheckIcon(props: LucideProps) {
  return <CircleCheck size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
