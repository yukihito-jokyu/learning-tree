import type { LucideProps } from "lucide-react";
import { Folder } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function FolderIcon(props: LucideProps) {
  return <Folder size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
