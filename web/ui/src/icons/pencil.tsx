import type { LucideProps } from "lucide-react";
import { Pencil } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function PencilIcon(props: LucideProps) {
  return <Pencil size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
