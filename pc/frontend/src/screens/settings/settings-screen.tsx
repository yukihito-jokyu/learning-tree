import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { projectsRootKey } from "../../projects-root";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { themeKey, toTheme } from "../../theme";
import { ProjectsRootField } from "./projects-root-field";
import { ThemeField } from "./theme-field";

// 設定の画面。今は表示と作業フォルダの欄だけを出す
export function SettingsScreen() {
  const { data, error, isPending, refetch } = useQuery(appSettingListQueryOptions());

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-6 w-1/3" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-11 w-40" />
        </div>
      );
    }
    if (error !== null) {
      const text = errorMessage(error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      );
    }
    // 作業フォルダが決まるまでは門が設定の画面を出さないので、ふつうは必ずある
    const projectsRoot = data.find((setting) => setting.key === projectsRootKey)?.value ?? "";
    const theme = toTheme(data.find((setting) => setting.key === themeKey)?.value);
    return (
      <div className="flex flex-col gap-8">
        <ThemeField theme={theme} />
        <ProjectsRootField projectsRoot={projectsRoot} />
      </div>
    );
  };

  return (
    <div className="flex max-w-3xl flex-col gap-8 p-8">
      <h1 className="text-title">設定</h1>
      {body()}
    </div>
  );
}
