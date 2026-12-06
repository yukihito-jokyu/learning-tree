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

// 設定の画面。今は作業フォルダと表示の区画だけを出す。並びはデザインどおり表示を最後にする
export function SettingsScreen() {
  const { data, error, isPending, refetch } = useQuery(appSettingListQueryOptions());

  const body = () => {
    if (isPending) {
      return (
        <>
          <Skeleton className="h-36 w-full rounded-lg" />
          <Skeleton className="h-28 w-full rounded-lg" />
        </>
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
      <>
        <ProjectsRootField projectsRoot={projectsRoot} />
        <ThemeField theme={theme} />
      </>
    );
  };

  return (
    <div className="flex flex-col gap-6 px-8 pt-7 pb-12">
      <h1 className="text-title">設定</h1>
      <div className="flex w-full max-w-215 flex-col gap-6">{body()}</div>
    </div>
  );
}
