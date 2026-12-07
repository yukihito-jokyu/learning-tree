import type { LucideProps } from "lucide-react";
import { Pause } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function PauseIcon(props: LucideProps) {
  return <Pause size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
