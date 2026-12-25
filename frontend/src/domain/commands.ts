import type { Asset, DialogueStyle, Element, Node, Project, Scene } from "../../bindings/scenekit/internal/project";
import { effectiveDialogueStyle, isDefaultDialogueStyle } from "./dialogue";
import {
  defaultElement,
  elementDependentNodes,
  validateAssetMetadataLocal,
  validateDialogueStyleDraft,
  validateElementDraft,
  sceneVariableNames,
  type ElementKind,
} from "./elements";
import { migrateToV2, MigrationError } from "./migration";
import { validatePlaceholders } from "./text";
import { validateProjectName } from "./project";

export class CommandError extends Error {
  readonly fieldPath?: string;

  constructor(message: string, fieldPath?: string) {
    super(message);
    this.name = "CommandError";
    this.fieldPath = fieldPath;
  }
}

export interface ElementChanges {
  name?: string;
  x?: number;
  y?: number;
  width?: number;
  height?: number;
  opacity?: number;
  visible?: boolean;
  locked?: boolean;
  props?: Record<string, unknown>;
}

export type ReorderDirection = "up" | "down";

function requireScene(project: Project, sceneId: string): Scene {
  const scene = (project.scenes ?? []).find((candidate) => candidate.id === sceneId);
  if (!scene) {
    throw new CommandError("The selected scene no longer exists.", "sceneId");
  }
  return scene;
}

function replaceScene(project: Project, sceneId: string, updater: (scene: Scene) => Scene): Project {
  requireScene(project, sceneId);
  const scenes = (project.scenes ?? []).map((scene) => (scene.id === sceneId ? updater(scene) : scene));
  return { ...project, scenes };
}

function replaceElement(scene: Scene, elementId: string, updater: (element: Element) => Element): Scene {
  const elements = scene.elements ?? [];
  if (!elements.some((element) => element.id === elementId)) {
    throw new CommandError("The selected element no longer exists.", "elementId");
  }
  return {
    ...scene,
    elements: elements.map((element) => (element.id === elementId ? updater(element) : element)),
  };
}

function idExists(project: Project, id: string): boolean {
  if (project.id === id) {
    return true;
  }
  const has = (items: { id: string }[] | null | undefined): boolean => (items ?? []).some((item) => item.id === id);
  if (has(project.assets) || has(project.variables) || has(project.scenes)) {
    return true;
  }
  for (const scene of project.scenes ?? []) {
    if (has(scene.variables) || has(scene.elements) || has(scene.exits) || has(scene.graph?.nodes) || has(scene.graph?.edges)) {
      return true;
    }
    for (const node of scene.graph?.nodes ?? []) {
      const options = node.data?.options;
      const lines = node.data?.lines;
      if (Array.isArray(options) && options.some((option) => isRecord(option) && option.id === id)) {
        return true;
      }
      if (Array.isArray(lines) && lines.some((line) => isRecord(line) && line.id === id)) {
        return true;
      }
    }
  }
  return has(project.story?.nodes) || has(project.story?.edges);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function requireUniqueId(project: Project, id: string, fieldPath: string): void {
  if (!id || !id.trim()) {
    throw new CommandError("A new identifier could not be generated.", fieldPath);
  }
  if (idExists(project, id)) {
    throw new CommandError("The generated identifier is already in use.", fieldPath);
  }
}

/** Upgrades v1 projects to v2 before writing fields introduced in v2. */
function ensureV2(project: Project): Project {
  try {
    return migrateToV2(project);
  } catch (err) {
    if (err instanceof MigrationError) {
      throw new CommandError(err.message, err.fieldPath);
    }
    throw err;
  }
}

export function renameProject(project: Project, name: string): Project {
  const trimmed = name.trim();
  const message = validateProjectName(trimmed);
  if (message) {
    throw new CommandError(message, "name");
  }
  if (project.name === trimmed) {
    return project;
  }
  return { ...project, name: trimmed };
}

export function renameScene(project: Project, sceneId: string, name: string): Project {
  const trimmed = name.trim();
  if (!trimmed) {
    throw new CommandError("Scene name is required.", "name");
  }
  if ([...trimmed].length > 120) {
    throw new CommandError("Scene name must be at most 120 characters.", "name");
  }
  return replaceScene(project, sceneId, (scene) => ({ ...scene, name: trimmed }));
}

export function addScene(project: Project, sceneId: string, enterNodeId: string): Project {
  requireUniqueId(project, sceneId, "scenes");
  requireUniqueId(project, enterNodeId, "graph.nodes");
  const existingNames = new Set((project.scenes ?? []).map((scene) => scene.name));
  let ordinal = (project.scenes ?? []).length + 1;
  while (existingNames.has(`Scene ${ordinal}`)) {
    ordinal += 1;
  }
  const scene: Scene = {
    id: sceneId,
    name: `Scene ${ordinal}`,
    variables: [],
    elements: [],
    exits: [],
    graph: {
      nodes: [{ id: enterNodeId, kind: "enter", x: 0, y: 0, data: {} }],
      edges: [],
    },
  };
  return { ...project, scenes: [...(project.scenes ?? []), scene] };
}

export function addElement(project: Project, sceneId: string, element: Element): Project {
  const scene = requireScene(project, sceneId);
  if (idExists(project, element.id)) {
    throw new CommandError("The generated element identifier is already in use.", "id");
  }
  const error = validateElementDraft(element, project, scene);
  if (error) {
    throw new CommandError(error.message, error.fieldPath);
  }
  return replaceScene(project, sceneId, (current) => ({
    ...current,
    elements: [...(current.elements ?? []), element],
  }));
}

/** Creates an element of the given kind at a default position. */
export function createElement(project: Project, sceneId: string, kind: ElementKind, id: string): { project: Project; element: Element } {
  const scene = requireScene(project, sceneId);
  requireUniqueId(project, id, "elements");
  const ordinal = (scene.elements ?? []).filter((element) => element.kind === kind).length + 1;
  const element = defaultElement(kind, id, ordinal, project.resolution);
  return { project: addElement(project, sceneId, element), element };
}

export function updateElement(project: Project, sceneId: string, elementId: string, changes: ElementChanges): Project {
  const next = replaceScene(project, sceneId, (current) =>
    replaceElement(current, elementId, (element) => {
      const merged: Element = {
        ...element,
        ...(changes.name !== undefined ? { name: changes.name.trim() } : {}),
        ...(changes.x !== undefined ? { x: changes.x } : {}),
        ...(changes.y !== undefined ? { y: changes.y } : {}),
        ...(changes.width !== undefined ? { width: changes.width } : {}),
        ...(changes.height !== undefined ? { height: changes.height } : {}),
        ...(changes.opacity !== undefined ? { opacity: changes.opacity } : {}),
        ...(changes.visible !== undefined ? { visible: changes.visible } : {}),
        ...(changes.locked !== undefined ? { locked: changes.locked } : {}),
        ...(changes.props !== undefined ? { props: changes.props } : {}),
      };
      return merged;
    }),
  );
  const updatedScene = requireScene(next, sceneId);
  const updatedElement = (updatedScene.elements ?? []).find((element) => element.id === elementId);
  if (!updatedElement) {
    throw new CommandError("The selected element no longer exists.", "elementId");
  }
  const error = validateElementDraft(updatedElement, next, updatedScene);
  if (error) {
    throw new CommandError(error.message, error.fieldPath);
  }
  return next;
}

/**
 * Deletes an element and every graph node referencing it, plus incident edges,
 * in one undoable transformation so no dangling IDs remain.
 */
export function deleteElement(project: Project, sceneId: string, elementId: string): Project {
  return replaceScene(project, sceneId, (scene) => {
    if (!(scene.elements ?? []).some((element) => element.id === elementId)) {
      throw new CommandError("The selected element no longer exists.", "elementId");
    }
    const dependent = new Set(elementDependentNodes(scene, elementId));
    const nodes = (scene.graph?.nodes ?? []).filter((node) => !dependent.has(node.id));
    const edges = (scene.graph?.edges ?? []).filter((edge) => !dependent.has(edge.from) && !dependent.has(edge.to));
    return {
      ...scene,
      elements: (scene.elements ?? []).filter((element) => element.id !== elementId),
      graph: { nodes, edges },
    };
  });
}

export function duplicateElement(project: Project, sceneId: string, elementId: string, newId: string): { project: Project; element: Element } {
  const scene = requireScene(project, sceneId);
  const source = (scene.elements ?? []).find((element) => element.id === elementId);
  if (!source) {
    throw new CommandError("The selected element no longer exists.", "elementId");
  }
  requireUniqueId(project, newId, "elements");
  const copy: Element = {
    ...source,
    id: newId,
    name: `${source.name} copy`,
    x: source.x + 24,
    y: source.y + 24,
    props: { ...(source.props ?? {}) },
  };
  return { project: addElement(project, sceneId, copy), element: copy };
}

export function reorderElement(project: Project, sceneId: string, elementId: string, direction: ReorderDirection): Project {
  const scene = requireScene(project, sceneId);
  const elements = [...(scene.elements ?? [])];
  const index = elements.findIndex((element) => element.id === elementId);
  if (index < 0) {
    throw new CommandError("The selected element no longer exists.", "elementId");
  }
  const target = direction === "up" ? index + 1 : index - 1;
  if (target < 0 || target >= elements.length) {
    return project;
  }
  const [element] = elements.splice(index, 1);
  elements.splice(target, 0, element);
  return replaceScene(project, sceneId, (current) => ({ ...current, elements }));
}

export function updateDialogueStyle(project: Project, patch: Partial<DialogueStyle>): Project {
  const upgraded = ensureV2(project);
  const merged = { ...effectiveDialogueStyle(upgraded.dialogueStyle, upgraded.resolution), ...patch };
  const clean: DialogueStyle = {
    x: merged.x,
    y: merged.y,
    width: merged.width,
    height: merged.height,
    opacity: merged.opacity,
    visible: merged.visible,
    entrance: merged.entrance,
    durationMs: merged.durationMs,
  };
  if (merged.boxAssetId) {
    clean.boxAssetId = merged.boxAssetId;
  }
  if (merged.fontAssetId) {
    clean.fontAssetId = merged.fontAssetId;
  }
  const error = validateDialogueStyleDraft(clean, upgraded);
  if (error) {
    throw new CommandError(error.message, error.fieldPath);
  }
  if (isDefaultDialogueStyle(clean, upgraded.resolution)) {
    const rest = { ...upgraded };
    delete rest.dialogueStyle;
    return rest;
  }
  return { ...upgraded, dialogueStyle: clean };
}

export function addDialogueLine(project: Project, sceneId: string, nodeId: string): Project {
  requireUniqueId(project, nodeId, "graph.nodes");
  return replaceScene(project, sceneId, (scene) => {
    if ((scene.graph?.nodes ?? []).some((node) => node.kind === "dialogue")) {
      throw new CommandError("This scene already has a dialogue line to edit.", "dialogue");
    }
    const node: Node = {
      id: nodeId,
      kind: "dialogue",
      x: 300,
      y: 160,
      data: { speaker: "", text: "" },
    };
    return {
      ...scene,
      graph: {
        nodes: [...(scene.graph?.nodes ?? []), node],
        edges: [...(scene.graph?.edges ?? [])],
      },
    };
  });
}

export function updateDialogueContent(project: Project, sceneId: string, patch: { speaker?: string; text?: string }): Project {
  return replaceScene(project, sceneId, (scene) => {
    const nodes = scene.graph?.nodes ?? [];
    const index = nodes.findIndex((node) => node.kind === "dialogue");
    if (index < 0) {
      throw new CommandError("Add a dialogue line before editing its content.", "dialogue");
    }
    const node = nodes[index];
    const nextText = patch.text ?? (typeof node.data?.text === "string" ? node.data.text : "");
    const placeholderError = validatePlaceholders(nextText, sceneVariableNames(project, scene));
    if (placeholderError) {
      throw new CommandError(placeholderError, "text");
    }
    const nextSpeaker = patch.speaker ?? (typeof node.data?.speaker === "string" ? node.data.speaker : "");
    const nextNodes = nodes.map((candidate, candidateIndex) =>
      candidateIndex === index
        ? { ...candidate, data: { ...(candidate.data ?? {}), speaker: nextSpeaker, text: nextText } }
        : candidate,
    );
    return { ...scene, graph: { nodes: nextNodes, edges: scene.graph?.edges ?? [] } };
  });
}

export function addAsset(project: Project, asset: Asset): Project {
  const target = asset.kind === "font" ? ensureV2(project) : project;
  const error = validateAssetMetadataLocal(target, asset);
  if (error) {
    throw new CommandError(error.message, error.fieldPath);
  }
  return { ...target, assets: [...(target.assets ?? []), { ...asset }] };
}

/**
 * Relinks an asset by registering the new copied file and rewriting every
 * reference from the old asset ID to the new one in a single undoable step.
 */
export function relinkAsset(project: Project, oldAssetId: string, replacement: Asset): Project {
  const assets = project.assets ?? [];
  const existing = assets.find((asset) => asset.id === oldAssetId);
  if (!existing) {
    throw new CommandError("The asset no longer exists.", "assetId");
  }
  if (existing.kind !== replacement.kind) {
    throw new CommandError(`Choose a ${existing.kind} file to relink this asset.`, "kind");
  }
  if (assets.some((asset) => asset.path === replacement.path)) {
    throw new CommandError("Another asset already uses this file path.", "path");
  }
  const newId = replacement.id;
  const withAsset = addAsset(project, replacement);
  const scenes = (withAsset.scenes ?? []).map((scene) => {
    const elements = (scene.elements ?? []).map((element) => {
      if (element.props && element.props.assetId === oldAssetId) {
        return { ...element, props: { ...element.props, assetId: newId } };
      }
      return element;
    });
    const nodes = (scene.graph?.nodes ?? []).map((node) => {
      if (node.data && node.data.assetId === oldAssetId) {
        return { ...node, data: { ...node.data, assetId: newId } };
      }
      return node;
    });
    return { ...scene, elements, graph: { nodes, edges: scene.graph?.edges ?? [] } };
  });
  const dialogueStyle = withAsset.dialogueStyle
    ? {
        ...withAsset.dialogueStyle,
        ...(withAsset.dialogueStyle.boxAssetId === oldAssetId ? { boxAssetId: newId } : {}),
        ...(withAsset.dialogueStyle.fontAssetId === oldAssetId ? { fontAssetId: newId } : {}),
      }
    : undefined;
  return {
    ...withAsset,
    ...(dialogueStyle ? { dialogueStyle } : {}),
    assets: (withAsset.assets ?? []).filter((asset) => asset.id !== oldAssetId),
    scenes,
  };
}
