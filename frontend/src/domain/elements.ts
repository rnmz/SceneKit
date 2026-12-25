import type { Asset, DialogueStyle, Element, Project, Resolution, Scene } from "../../bindings/scenekit/internal/project";
import { isEntrancePreset, MAX_ENTRANCE_MS, MIN_ENTRANCE_MS } from "./dialogue";
import { validatePlaceholders } from "./text";

export type ElementKind = "text" | "image" | "button" | "panel";

export const ELEMENT_KINDS: ElementKind[] = ["text", "image", "button", "panel"];
export const FIT_MODES = ["contain", "cover", "fill"] as const;
export type FitMode = (typeof FIT_MODES)[number];
export const COLOR_PATTERN = /^#[0-9A-Fa-f]{6}$/;

export interface FieldError {
  message: string;
  fieldPath: string;
}

export function isElementKind(kind: string): kind is ElementKind {
  return (ELEMENT_KINDS as string[]).includes(kind);
}

export function isFitMode(value: string): value is FitMode {
  return (FIT_MODES as readonly string[]).includes(value);
}

export function elementKindLabel(kind: string): string {
  switch (kind) {
    case "text":
      return "Text";
    case "image":
      return "Image";
    case "button":
      return "Button";
    case "panel":
      return "Panel";
    default:
      return "Element";
  }
}

export function elementProps(element: Element): Record<string, unknown> {
  return element.props ?? {};
}

function centeredBox(resolution: Resolution, width: number, height: number, topRatio: number): Pick<Element, "x" | "y" | "width" | "height"> {
  const clampedWidth = Math.min(width, resolution.width);
  const clampedHeight = Math.min(height, resolution.height);
  return {
    x: Math.round((resolution.width - clampedWidth) / 2),
    y: Math.round(resolution.height * topRatio),
    width: Math.round(clampedWidth),
    height: Math.round(clampedHeight),
  };
}

/** Creates a valid new element with kind-specific default props. */
export function defaultElement(kind: ElementKind, id: string, ordinal: number, resolution: Resolution): Element {
  const base = {
    id,
    kind,
    name: `${elementKindLabel(kind)} ${ordinal}`,
    visible: true,
    locked: false,
    opacity: 1,
  };
  switch (kind) {
    case "text":
      return {
        ...base,
        ...centeredBox(resolution, resolution.width * 0.4, Math.max(64, resolution.height * 0.09), 0.12),
        props: { text: "New text", fontSize: 48, color: "#302923" },
      };
    case "image": {
      const width = resolution.width * 0.28;
      return {
        ...base,
        ...centeredBox(resolution, width, width * (9 / 16), 0.26),
        props: { fit: "contain" },
      };
    }
    case "button":
      return {
        ...base,
        ...centeredBox(resolution, 320, 72, 0.78),
        props: { label: "Button", background: "#BD5336", color: "#FFFFFF" },
      };
    case "panel":
      return {
        ...base,
        ...centeredBox(resolution, resolution.width * 0.36, resolution.height * 0.24, 0.2),
        props: { background: "#F6F2EC" },
      };
  }
}

export function sceneVariableNames(project: Project, scene: Scene): Set<string> {
  const names = new Set<string>();
  for (const variable of project.variables ?? []) {
    names.add(variable.name);
  }
  for (const variable of scene.variables ?? []) {
    names.add(variable.name);
  }
  return names;
}

export function findAsset(project: Project, assetId: string): Asset | undefined {
  return (project.assets ?? []).find((asset) => asset.id === assetId);
}

function exactKeys(props: Record<string, unknown>, required: string[], optional: string[] = []): boolean {
  const keys = Object.keys(props);
  return required.every((key) => key in props) && keys.every((key) => required.includes(key) || optional.includes(key));
}

export function validateElementDraft(element: Element, project: Project, scene: Scene): FieldError | null {
  if (element.name.trim().length === 0) {
    return { message: "Element name is required.", fieldPath: "name" };
  }
  if (!Number.isFinite(element.x) || !Number.isFinite(element.y)) {
    return { message: "Element position must be finite.", fieldPath: "x" };
  }
  if (!Number.isFinite(element.width) || element.width <= 0) {
    return { message: "Element width must be positive.", fieldPath: "width" };
  }
  if (!Number.isFinite(element.height) || element.height <= 0) {
    return { message: "Element height must be positive.", fieldPath: "height" };
  }
  if (!Number.isFinite(element.opacity) || element.opacity < 0 || element.opacity > 1) {
    return { message: "Opacity must be between 0 and 1.", fieldPath: "opacity" };
  }
  const props = elementProps(element);
  switch (element.kind) {
    case "text": {
      if (!exactKeys(props, ["text", "fontSize", "color"])) {
        return { message: "Text elements require text, fontSize and color.", fieldPath: "props" };
      }
      if (typeof props.text !== "string") {
        return { message: "Text must be a string.", fieldPath: "props.text" };
      }
      const fontSize = props.fontSize;
      if (typeof fontSize !== "number" || !Number.isFinite(fontSize) || fontSize <= 0) {
        return { message: "Font size must be positive.", fieldPath: "props.fontSize" };
      }
      if (typeof props.color !== "string" || !COLOR_PATTERN.test(props.color)) {
        return { message: "Color must use #RRGGBB.", fieldPath: "props.color" };
      }
      const placeholderError = validatePlaceholders(props.text, sceneVariableNames(project, scene));
      if (placeholderError) {
        return { message: placeholderError, fieldPath: "props.text" };
      }
      return null;
    }
    case "button": {
      if (!exactKeys(props, ["label", "background", "color"])) {
        return { message: "Button elements require label, background and color.", fieldPath: "props" };
      }
      if (typeof props.label !== "string") {
        return { message: "Label must be a string.", fieldPath: "props.label" };
      }
      if (typeof props.background !== "string" || !COLOR_PATTERN.test(props.background)) {
        return { message: "Background must use #RRGGBB.", fieldPath: "props.background" };
      }
      if (typeof props.color !== "string" || !COLOR_PATTERN.test(props.color)) {
        return { message: "Color must use #RRGGBB.", fieldPath: "props.color" };
      }
      return null;
    }
    case "image": {
      if (!exactKeys(props, ["fit"], ["assetId"])) {
        return { message: "Image elements require fit and an optional assetId.", fieldPath: "props" };
      }
      if (typeof props.fit !== "string" || !isFitMode(props.fit)) {
        return { message: 'Fit must be "contain", "cover" or "fill".', fieldPath: "props.fit" };
      }
      if (props.assetId !== undefined) {
        if (typeof props.assetId !== "string") {
          return { message: "Asset id must be a string.", fieldPath: "props.assetId" };
        }
        if (props.assetId.length > 0) {
          const asset = findAsset(project, props.assetId);
          if (!asset) {
            return { message: "The selected image asset does not exist.", fieldPath: "props.assetId" };
          }
          if (asset.kind !== "image") {
            return { message: "Image elements require an image asset.", fieldPath: "props.assetId" };
          }
        }
      }
      return null;
    }
    case "panel": {
      if (!exactKeys(props, ["background"])) {
        return { message: "Panel elements require background.", fieldPath: "props" };
      }
      if (typeof props.background !== "string" || !COLOR_PATTERN.test(props.background)) {
        return { message: "Background must use #RRGGBB.", fieldPath: "props.background" };
      }
      return null;
    }
    default:
      return { message: `Unsupported element kind "${element.kind}".`, fieldPath: "kind" };
  }
}

export function validateDialogueStyleDraft(style: DialogueStyle, project: Project): FieldError | null {
  if (!Number.isFinite(style.x) || !Number.isFinite(style.y)) {
    return { message: "Dialogue position must be finite.", fieldPath: "dialogueStyle.x" };
  }
  if (!Number.isFinite(style.width) || style.width <= 0) {
    return { message: "Dialogue width must be positive.", fieldPath: "dialogueStyle.width" };
  }
  if (!Number.isFinite(style.height) || style.height <= 0) {
    return { message: "Dialogue height must be positive.", fieldPath: "dialogueStyle.height" };
  }
  if (!Number.isFinite(style.opacity) || style.opacity < 0 || style.opacity > 1) {
    return { message: "Dialogue opacity must be between 0 and 1.", fieldPath: "dialogueStyle.opacity" };
  }
  if (!isEntrancePreset(style.entrance)) {
    return { message: `Unsupported entrance "${style.entrance}".`, fieldPath: "dialogueStyle.entrance" };
  }
  if (!Number.isInteger(style.durationMs) || style.durationMs < MIN_ENTRANCE_MS || style.durationMs > MAX_ENTRANCE_MS) {
    return {
      message: `Entrance duration must be a whole number between ${MIN_ENTRANCE_MS} and ${MAX_ENTRANCE_MS} ms.`,
      fieldPath: "dialogueStyle.durationMs",
    };
  }
  if (style.boxAssetId) {
    const box = findAsset(project, style.boxAssetId);
    if (!box) {
      return { message: "The dialogue box image asset does not exist.", fieldPath: "dialogueStyle.boxAssetId" };
    }
    if (box.kind !== "image") {
      return { message: "Dialogue box image must be an image asset.", fieldPath: "dialogueStyle.boxAssetId" };
    }
  }
  if (style.fontAssetId) {
    const font = findAsset(project, style.fontAssetId);
    if (!font) {
      return { message: "The dialogue font asset does not exist.", fieldPath: "dialogueStyle.fontAssetId" };
    }
    if (font.kind !== "font") {
      return { message: "Dialogue font must be a TTF font asset.", fieldPath: "dialogueStyle.fontAssetId" };
    }
  }
  return null;
}

/** Graph nodes that reference an element through elementId. */
export function elementDependentNodes(scene: Scene, elementId: string): string[] {
  return (scene.graph?.nodes ?? [])
    .filter((node) => node.data?.elementId === elementId)
    .map((node) => node.id);
}

export function validateAssetMetadataLocal(project: Project, asset: Asset): FieldError | null {
  if (!asset.id || !asset.id.trim()) {
    return { message: "Asset id is required.", fieldPath: "id" };
  }
  if ((project.assets ?? []).some((candidate) => candidate.id === asset.id)) {
    return { message: "Asset id is already used.", fieldPath: "id" };
  }
  if (!asset.name.trim()) {
    return { message: "Asset name is required.", fieldPath: "name" };
  }
  const prefixes: Record<string, string> = {
    image: "assets/images/",
    audio: "assets/audio/",
    video: "assets/video/",
    font: "assets/fonts/",
  };
  const prefix = prefixes[asset.kind];
  if (!prefix) {
    return { message: `Unsupported asset kind "${asset.kind}".`, fieldPath: "kind" };
  }
  if (!asset.path.startsWith(prefix) || asset.path.length <= prefix.length) {
    return { message: `Asset path must be stored under ${prefix}.`, fieldPath: "path" };
  }
  if (asset.sizeBytes < 0) {
    return { message: "Asset size must not be negative.", fieldPath: "sizeBytes" };
  }
  return null;
}
