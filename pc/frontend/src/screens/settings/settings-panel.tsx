import type * as React from "react";

type SettingsPanelProps = {
  // 見出しの id。区画の名前にし、中の欄からも aria-labelledby で指せる
  headingId: string;
  title: string;
  children: React.ReactNode;
};

// 設定の1つの区画。デザインの Settings.dc.html どおり、面の地・細い枠・角丸の中に見出しと欄を縦に並べる
export function SettingsPanel({ headingId, title, children }: SettingsPanelProps) {
  return (
    <section
      aria-labelledby={headingId}
      className="flex flex-col gap-3.5 rounded-lg border border-border bg-card px-6 py-5"
    >
      <h2 id={headingId} className="text-subheading">
        {title}
      </h2>
      {children}
    </section>
  );
}
