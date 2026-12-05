import type { LucideProps } from "lucide-react";
import { TriangleAlert } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function TriangleAlertIcon(props: LucideProps) {
  return <TriangleAlert size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
