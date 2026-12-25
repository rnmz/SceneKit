import { describe, expect, it } from "vitest";

import { applyTheme, loadTheme, nextTheme, saveTheme, THEME_STORAGE_KEY, type ThemeStorage } from "./theme";

function memoryStorage(initial: Record<string, string> = {}): ThemeStorage & { values: Record<string, string> } {
  const values = { ...initial };
  return {
    values,
    getItem: (key) => (key in values ? values[key] : null),
    setItem: (key, value) => {
      values[key] = value;
    },
  };
}

describe("theme preference", () => {
  it("opens in light mode on first launch", () => {
    expect(loadTheme(memoryStorage())).toBe("light");
    expect(loadTheme(null)).toBe("light");
  });

  it("remembers an explicit dark preference", () => {
    const storage = memoryStorage();
    expect(saveTheme(storage, "dark")).toBe(true);
    expect(storage.values[THEME_STORAGE_KEY]).toBe("dark");
    expect(loadTheme(storage)).toBe("dark");
    expect(nextTheme("dark")).toBe("light");
    expect(nextTheme("light")).toBe("dark");
  });

  it("ignores unknown values and storage failures", () => {
    expect(loadTheme(memoryStorage({ [THEME_STORAGE_KEY]: "sepia" }))).toBe("light");
    const failing: ThemeStorage = {
      getItem: () => {
        throw new Error("blocked");
      },
      setItem: () => {
        throw new Error("blocked");
      },
    };
    expect(loadTheme(failing)).toBe("light");
    expect(saveTheme(failing, "dark")).toBe(false);
  });

  it("applies the theme to the root dataset", () => {
    const root = { dataset: {} as Record<string, string> } as unknown as HTMLElement;
    applyTheme("dark", root);
    expect(root.dataset.theme).toBe("dark");
    applyTheme("light", root);
    expect(root.dataset.theme).toBe("light");
  });
});
