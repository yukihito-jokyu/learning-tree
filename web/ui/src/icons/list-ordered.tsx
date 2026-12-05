import type { LucideProps } from "lucide-react";
import { ListOrdered } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function ListOrderedIcon(props: LucideProps) {
  return <ListOrdered size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
