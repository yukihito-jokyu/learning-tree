import type { LucideProps } from "lucide-react";
import { Check } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function CheckIcon(props: LucideProps) {
  return <Check size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
