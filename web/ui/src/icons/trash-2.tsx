import type { LucideProps } from "lucide-react";
import { Trash2 } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function Trash2Icon(props: LucideProps) {
  return <Trash2 size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
