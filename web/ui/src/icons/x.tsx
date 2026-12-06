import type { LucideProps } from "lucide-react";
import { X } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function XIcon(props: LucideProps) {
  return <X size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
