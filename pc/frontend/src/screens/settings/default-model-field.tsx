import { Banner } from "@learning-tree/ui/components/banner";
import { Select } from "@learning-tree/ui/components/select";
import type { AgentConnectionResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useDefaultModel } from "./use-default-model";

type DefaultModelFieldProps = {
  connection: AgentConnectionResponse;
};

// 1つの作成の AI の既定のモデル（ui.md の設定の「Claude CodeとCodexのそれぞれの既定のモデル」）。判断は use-default-model.ts
export function DefaultModelField({ connection }: DefaultModelFieldProps) {
  const { choices, selected, disabled, save, fieldError, bannerText } = useDefaultModel(connection);
  return (
    <>
      <Select
        label="既定のモデル"
        value={selected}
        disabled={disabled}
        error={fieldError}
        onChange={(event) => {
          save(event.target.value);
        }}
      >
        {choices.map((choice) => (
          <option key={choice.value} value={choice.value}>
            {choice.label}
          </option>
        ))}
      </Select>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
    </>
  );
}
