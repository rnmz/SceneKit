import type { Diagnostic, Project, Scene } from "../../bindings/scenekit/internal/project";

export const MAX_PROJECT_NAME_LENGTH = 120;
export const MAX_CANVAS_DIMENSION = 16384;
export const DEFAULT_RESOLUTION = { width: 1920, height: 1080 } as const;

export function validateProjectName(name: string): string | null {
  const trimmed = name.trim();
  if (trimmed.length === 0) {
    return "Project name is required.";
  }
  if ([...trimmed].length > MAX_PROJECT_NAME_LENGTH) {
    return `Project name must be at most ${MAX_PROJECT_NAME_LENGTH} characters.`;
  }
  return null;
}

export function validateResolutionInput(width: number, height: number): string | null {
  if (!Number.isInteger(width) || width < 1 || width > MAX_CANVAS_DIMENSION) {
    return `Width must be a whole number between 1 and ${MAX_CANVAS_DIMENSION}.`;
  }
  if (!Number.isInteger(height) || height < 1 || height > MAX_CANVAS_DIMENSION) {
    return `Height must be a whole number between 1 and ${MAX_CANVAS_DIMENSION}.`;
  }
  return null;
}

export interface SceneSummary {
  id: string;
  name: string;
  elementCount: number;
  nodeCount: number;
  exits: { id: string; label: string }[];
}

function sceneList(project: Project): Scene[] {
  return project.scenes ?? [];
}

export function summarizeScenes(project: Project): SceneSummary[] {
  return sceneList(project).map((scene) => ({
    id: scene.id,
    name: scene.name,
    elementCount: (scene.elements ?? []).length,
    nodeCount: (scene.graph?.nodes ?? []).length,
    exits: (scene.exits ?? []).map((exit) => ({ id: exit.id, label: exit.label })),
  }));
}

export interface VariableRow {
  id: string;
  name: string;
  type: string;
  initial: string;
  scope: string;
}

export function formatInitial(value: unknown): string {
  if (typeof value === "string") {
    return JSON.stringify(value);
  }
  if (typeof value === "number" || typeof value === "boolean") {
    return String(value);
  }
  return "—";
}

export function listVariables(project: Project): VariableRow[] {
  const rows: VariableRow[] = (project.variables ?? []).map((variable) => ({
    id: variable.id,
    name: variable.name,
    type: variable.type,
    initial: formatInitial(variable.initial),
    scope: "Story",
  }));
  for (const scene of sceneList(project)) {
    for (const variable of scene.variables ?? []) {
      rows.push({
        id: variable.id,
        name: variable.name,
        type: variable.type,
        initial: formatInitial(variable.initial),
        scope: scene.name,
      });
    }
  }
  return rows;
}

export interface StorySummary {
  startLabel: string;
  visitCount: number;
  endings: string[];
}

export function summarizeStory(project: Project): StorySummary {
  const nodes = project.story?.nodes ?? [];
  const scenes = sceneList(project);
  const visits = nodes.filter((node) => node.kind === "visit");
  const start = nodes.find((node) => node.id === project.story?.startId && node.kind === "visit");
  let startLabel = "No start visit";
  if (start) {
    const sceneId = start.data?.["sceneId"];
    const scene = scenes.find((candidate) => candidate.id === sceneId);
    startLabel = scene ? scene.name : "Unknown scene";
  }
  return {
    startLabel,
    visitCount: visits.length,
    endings: nodes.filter((node) => node.kind === "ending").map((node) => String(node.data?.["title"] ?? "")),
  };
}

export interface DiagnosticCounts {
  errors: number;
  warnings: number;
}

export function countDiagnostics(diagnostics: Diagnostic[]): DiagnosticCounts {
  let errors = 0;
  let warnings = 0;
  for (const diagnostic of diagnostics) {
    if (diagnostic.severity === "error") {
      errors += 1;
    } else if (diagnostic.severity === "warning") {
      warnings += 1;
    }
  }
  return { errors, warnings };
}

export function shortRevision(revision: string): string {
  if (revision.length <= 19) {
    return revision;
  }
  return `${revision.slice(0, 19)}…`;
}
