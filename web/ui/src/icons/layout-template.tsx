import type { LucideProps } from "lucide-react";
import { LayoutTemplate } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function LayoutTemplateIcon(props: LucideProps) {
  return <LayoutTemplate size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
