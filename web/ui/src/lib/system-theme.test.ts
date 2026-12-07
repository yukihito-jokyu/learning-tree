import { afterEach, describe, expect, it, vi } from "vitest";
import { watchSystemTheme } from "@learning-tree/ui/lib/system-theme";

// fakeDevice は端末の明暗をまねる。jsdom に matchMedia が無いので、change を手で起こせる形で置く
function fakeDevice(dark: boolean) {
  const query = Object.assign(new EventTarget(), { matches: dark });
  vi.stubGlobal("matchMedia", (media: string) => {
    expect(media).toBe("(prefers-color-scheme: dark)");
    return query;
  });
  return {
    change(next: boolean) {
      query.matches = next;
      query.dispatchEvent(new Event("change"));
    },
  };
}

describe("watchSystemTheme", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    delete document.documentElement.dataset.theme;
  });

  it.each([
    { name: "端末が暗なら dark を当てる", dark: true, want: "dark" },
    { name: "端末が明なら light を当てる", dark: false, want: "light" },
  ])("$name", ({ dark, want }) => {
    fakeDevice(dark);
    const stop = watchSystemTheme();
    expect(document.documentElement.dataset.theme).toBe(want);
    stop();
  });

  it.each([
    { name: "明から暗に変わったら dark に当て直す", from: false, to: true, want: "dark" },
    { name: "暗から明に変わったら light に当て直す", from: true, to: false, want: "light" },
  ])("$name", ({ from, to, want }) => {
    const device = fakeDevice(from);
    const stop = watchSystemTheme();
    device.change(to);
    expect(document.documentElement.dataset.theme).toBe(want);
    stop();
  });

  it("見るのをやめた後は、端末の明暗が変わっても当て直さない", () => {
    const device = fakeDevice(false);
    const stop = watchSystemTheme();
    stop();
    device.change(true);
    expect(document.documentElement.dataset.theme).toBe("light");
  });
});
