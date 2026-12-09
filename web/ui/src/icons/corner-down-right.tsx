import type { LucideProps } from "lucide-react";
import { CornerDownRight } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function CornerDownRightIcon(props: LucideProps) {
  return <CornerDownRight size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
