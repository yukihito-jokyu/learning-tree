import type { LucideProps } from "lucide-react";
import { Settings } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function SettingsIcon(props: LucideProps) {
  return <Settings size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
