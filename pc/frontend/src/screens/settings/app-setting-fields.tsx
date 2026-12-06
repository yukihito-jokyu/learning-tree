import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { projectsRootKey } from "../../projects-root";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { themeKey, toTheme } from "../../theme";
import { SettingsLoadError } from "./settings-load-error";
import { ProjectsRootField } from "./projects-root-field";
import { ThemeField } from "./theme-field";

// 設定の画面のうち、アプリの設定（表 app_settings）を読む区画。今は作業フォルダと表示を出し、間に既定の値の区画を差し込む。並びはデザインどおり表示を最後にする
type AppSettingFieldsProps = {
  // 作業フォルダと表示の間に置く区画（既定の値）。デザインどおり表示を最後にするため、間に差し込む
  children?: ReactNode;
};

export function AppSettingFields({ children }: AppSettingFieldsProps) {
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
    return (
      <SettingsLoadError
        error={error}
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
      {children}
      <ThemeField theme={theme} />
    </>
  );
}
