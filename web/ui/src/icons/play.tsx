import type { LucideProps } from "lucide-react";
import { Play } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function PlayIcon(props: LucideProps) {
  return <Play size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
