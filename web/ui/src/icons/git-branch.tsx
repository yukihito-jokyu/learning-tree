import type { LucideProps } from "lucide-react";
import { GitBranch } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function GitBranchIcon(props: LucideProps) {
  return <GitBranch size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
