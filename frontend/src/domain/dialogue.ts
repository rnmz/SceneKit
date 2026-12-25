import type { DialogueStyle, Resolution, Scene } from "../../bindings/scenekit/internal/project";

export const ENTRANCE_PRESETS = ["none", "fade", "rise", "slide", "pop"] as const;
export type EntrancePreset = (typeof ENTRANCE_PRESETS)[number];

export const MIN_ENTRANCE_MS = 100;
export const MAX_ENTRANCE_MS = 1600;

// Logical dialogue typography used by the shared canvas/preview box.
export const DIALOGUE_TEXT_PX = 42;
export const DIALOGUE_SPEAKER_PX = 34;
export const DIALOGUE_PADDING_X = 44;
export const DIALOGUE_PADDING_Y = 32;
export const DIALOGUE_RADIUS = 18;

/** Mirrors Go project.DefaultDialogueStyle: 6% inset, 68% top, 88% × 26%. */
export function defaultDialogueStyle(resolution: Resolution): DialogueStyle {
  return {
    x: Math.round(resolution.width * 0.06),
    y: Math.round(resolution.height * 0.68),
    width: Math.round(resolution.width * 0.88),
    height: Math.round(resolution.height * 0.26),
    opacity: 0.96,
    visible: true,
    entrance: "rise",
    durationMs: 450,
  };
}

/** Applies stored dialogueStyle fields over the built-in defaults. */
export function effectiveDialogueStyle(style: DialogueStyle | null | undefined, resolution: Resolution): DialogueStyle {
  const defaults = defaultDialogueStyle(resolution);
  if (!style) {
    return defaults;
  }
  return {
    x: style.x ?? defaults.x,
    y: style.y ?? defaults.y,
    width: style.width ?? defaults.width,
    height: style.height ?? defaults.height,
    opacity: style.opacity ?? defaults.opacity,
    visible: style.visible ?? defaults.visible,
    entrance: style.entrance ?? defaults.entrance,
    durationMs: style.durationMs ?? defaults.durationMs,
    ...(style.boxAssetId ? { boxAssetId: style.boxAssetId } : {}),
    ...(style.fontAssetId ? { fontAssetId: style.fontAssetId } : {}),
  };
}

export function isDefaultDialogueStyle(style: DialogueStyle, resolution: Resolution): boolean {
  const defaults = defaultDialogueStyle(resolution);
  return (
    style.x === defaults.x &&
    style.y === defaults.y &&
    style.width === defaults.width &&
    style.height === defaults.height &&
    style.opacity === defaults.opacity &&
    style.visible === defaults.visible &&
    style.entrance === defaults.entrance &&
    style.durationMs === defaults.durationMs &&
    !style.boxAssetId &&
    !style.fontAssetId
  );
}

export function isEntrancePreset(value: string): value is EntrancePreset {
  return (ENTRANCE_PRESETS as readonly string[]).includes(value);
}

export function dialoguePercent(logical: number, total: number): number {
  if (!Number.isFinite(logical) || !Number.isFinite(total) || total <= 0) {
    return 0;
  }
  return Math.round((logical / total) * 1000) / 10;
}

export function percentToLogical(percent: number, total: number): number {
  return Math.round((percent / 100) * total);
}

export interface DialogueLine {
  nodeId: string | null;
  speaker: string;
  text: string;
}

/** Studio edits the scene's first dialogue node until the graph editor lands. */
export function dialogueLine(scene: Scene): DialogueLine {
  const node = (scene.graph?.nodes ?? []).find((candidate) => candidate.kind === "dialogue");
  if (!node) {
    return { nodeId: null, speaker: "", text: "" };
  }
  const speaker = typeof node.data?.speaker === "string" ? node.data.speaker : "";
  const text = typeof node.data?.text === "string" ? node.data.text : "";
  return { nodeId: node.id, speaker, text };
}
