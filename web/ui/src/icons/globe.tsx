import type { LucideProps } from "lucide-react";
import { Globe } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function GlobeIcon(props: LucideProps) {
  return <Globe size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
