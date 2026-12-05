import type { LucideProps } from "lucide-react";
import { LoaderCircle } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function LoaderCircleIcon(props: LucideProps) {
  return <LoaderCircle size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
