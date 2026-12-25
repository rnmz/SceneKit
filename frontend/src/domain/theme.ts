export type Theme = "light" | "dark";

export const THEME_STORAGE_KEY = "scenekit.theme";

export interface ThemeStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

/** First launch opens in light mode; only an explicit saved dark choice overrides it. */
export function loadTheme(storage: ThemeStorage | null | undefined): Theme {
  if (!storage) {
    return "light";
  }
  try {
    return storage.getItem(THEME_STORAGE_KEY) === "dark" ? "dark" : "light";
  } catch {
    return "light";
  }
}

export function saveTheme(storage: ThemeStorage | null | undefined, theme: Theme): boolean {
  if (!storage) {
    return false;
  }
  try {
    storage.setItem(THEME_STORAGE_KEY, theme);
    return true;
  } catch {
    return false;
  }
}

export function nextTheme(theme: Theme): Theme {
  return theme === "dark" ? "light" : "dark";
}

export function applyTheme(theme: Theme, root: HTMLElement): void {
  root.dataset.theme = theme;
}
