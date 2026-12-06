import type { LucideProps } from "lucide-react";
import { FileText } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function FileTextIcon(props: LucideProps) {
  return <FileText size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
