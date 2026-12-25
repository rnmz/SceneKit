import { defineStore } from "pinia";
import { ref } from "vue";

import { applyTheme, loadTheme, nextTheme, saveTheme, type Theme, type ThemeStorage } from "../domain/theme";

function browserStorage(): ThemeStorage | null {
  try {
    return typeof localStorage !== "undefined" ? localStorage : null;
  } catch {
    return null;
  }
}

export const useEditorStore = defineStore("editor", () => {
  const theme = ref<Theme>(loadTheme(browserStorage()));
  const selectedSceneId = ref<string | null>(null);
  const selectedTarget = ref<string | null>(null);
  const zoom = ref(100);
  const diagnosticsOpen = ref(true);
  const animationKey = ref(0);

  function initTheme(): void {
    if (typeof document !== "undefined") {
      applyTheme(theme.value, document.documentElement);
    }
  }

  function toggleTheme(): void {
    theme.value = nextTheme(theme.value);
    saveTheme(browserStorage(), theme.value);
    initTheme();
  }

  function selectScene(sceneId: string): void {
    selectedSceneId.value = sceneId;
    selectedTarget.value = null;
    animationKey.value = 0;
  }

  function selectTarget(target: string | null): void {
    selectedTarget.value = target;
  }

  function setZoom(value: number): void {
    zoom.value = Math.min(200, Math.max(50, Math.round(value)));
  }

  function zoomBy(delta: number): void {
    setZoom(zoom.value + delta);
  }

  function fit(): void {
    zoom.value = 100;
  }

  function replayEntrance(): void {
    animationKey.value += 1;
  }

  return {
    theme,
    selectedSceneId,
    selectedTarget,
    zoom,
    diagnosticsOpen,
    animationKey,
    initTheme,
    toggleTheme,
    selectScene,
    selectTarget,
    setZoom,
    zoomBy,
    fit,
    replayEntrance,
  };
});
