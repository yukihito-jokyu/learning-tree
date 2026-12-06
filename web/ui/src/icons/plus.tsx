import type { LucideProps } from "lucide-react";
import { Plus } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function PlusIcon(props: LucideProps) {
  return <Plus size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
