import type { LucideProps } from "lucide-react";
import { Ellipsis } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function EllipsisIcon(props: LucideProps) {
  return <Ellipsis size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
