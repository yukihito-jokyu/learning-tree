import type { ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { FolderSetupScreen } from "./folder-setup-screen";

const projectsRootKey = "projects_root";

type FolderSetupGateProps = {
  // 作業フォルダが決まっているときに出す中身
  children: ReactNode;
};

// 作業フォルダ（projects_root）が保存されるまで、どの住所でも中身の代わりに作業フォルダを選ぶ画面を出す
export function FolderSetupGate({ children }: FolderSetupGateProps) {
  const { data, error, isPending, refetch } = useQuery(appSettingListQueryOptions());

  if (isPending) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-background p-8">
        <div className="flex w-full max-w-xl flex-col gap-4">
          <Skeleton className="h-9 w-2/3" />
          <Skeleton className="h-6 w-full" />
          <Skeleton className="h-12 w-full" />
        </div>
      </main>
    );
  }

  if (error !== null) {
    const text = errorMessage(error);
    return (
      <main className="flex min-h-screen items-center justify-center bg-background text-foreground">
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      </main>
    );
  }

  if (!data.some((setting) => setting.key === projectsRootKey)) {
    return <FolderSetupScreen projectsRootKey={projectsRootKey} />;
  }

  return children;
}
