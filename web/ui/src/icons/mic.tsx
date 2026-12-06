import type { LucideProps } from "lucide-react";
import { Mic } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function MicIcon(props: LucideProps) {
  return <Mic size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
