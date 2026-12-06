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

// 設定の画面のうち、アプリの設定（表 app_settings）を読む区画。今は作業フォルダと表示だけを出す。並びはデザインどおり表示を最後にする
export function AppSettingFields() {
  const { data, error, isPending, refetch } = useQuery(appSettingListQueryOptions());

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
}
