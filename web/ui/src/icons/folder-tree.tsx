import type { LucideProps } from "lucide-react";
import { FolderTree } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function FolderTreeIcon(props: LucideProps) {
  return <FolderTree size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
