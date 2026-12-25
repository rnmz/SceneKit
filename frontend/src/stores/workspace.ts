import { defineStore } from "pinia";
import { computed, ref } from "vue";

import type {
  CreateProjectRequest,
  ErrorInfo,
  Session,
  ValidateProjectRequest,
} from "../../bindings/scenekit/internal/application";
import type { Asset, Diagnostic, Element, Project } from "../../bindings/scenekit/internal/project";
import { BridgeError, type ExportResult, type SaveResult, type SceneKitBridge } from "../bridge/types";
import * as commands from "../domain/commands";
import { CommandError } from "../domain/commands";
import type { ElementKind } from "../domain/elements";
import { cloneJson, jsonEqual } from "../domain/json";

export type ValidationMode = "draft" | "play";
export const HISTORY_LIMIT = 100;

function defaultNewId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `id-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function toErrorInfo(error: unknown): ErrorInfo {
  if (error instanceof BridgeError) {
    const info: ErrorInfo = {
      code: error.code,
      message: error.message,
      retryable: error.retryable,
    };
    if (error.fieldPath) {
      info.fieldPath = error.fieldPath;
    }
    if (error.entityId) {
      info.entityId = error.entityId;
    }
    return info;
  }
  if (error instanceof CommandError) {
    const info: ErrorInfo = {
      code: "INVALID_PROJECT",
      message: error.message,
      retryable: false,
    };
    if (error.fieldPath) {
      info.fieldPath = error.fieldPath;
    }
    return info;
  }
  return {
    code: "IO_ERROR",
    message: "The request failed unexpectedly.",
    retryable: true,
  };
}

/**
 * Document store with explicit bridge injection, bounded undo/redo snapshots,
 * a saved-content checkpoint independent of the undo cursor and asset handles.
 */
export function createWorkspaceStore(
  bridge: SceneKitBridge,
  storeId = "workspace",
  newId: () => string = defaultNewId,
) {
  return defineStore(storeId, () => {
    const workspaceId = ref<string | null>(null);
    const revision = ref<string | null>(null);
    const project = ref<Project | null>(null);
    const savedProject = ref<Project | null>(null);
    const past = ref<Project[]>([]);
    const future = ref<Project[]>([]);
    const busy = ref(false);
    const error = ref<ErrorInfo | null>(null);
    const diagnostics = ref<Diagnostic[]>([]);
    const diagnosticsMode = ref<ValidationMode>("draft");
    const savedAt = ref<string | null>(null);
    const lastMessage = ref("");
    const assetHandles = ref<Record<string, string>>({});
    const missingAssetIds = ref<Record<string, boolean>>({});
    const importMissing = ref<string[]>([]);

    const session = computed<Session | null>(() => {
      if (!workspaceId.value || !revision.value || !project.value) {
        return null;
      }
      return { workspaceId: workspaceId.value, revision: revision.value, project: project.value };
    });
    const dirty = computed(() =>
      project.value && savedProject.value ? !jsonEqual(project.value, savedProject.value) : false,
    );
    const canUndo = computed(() => past.value.length > 0);
    const canRedo = computed(() => future.value.length > 0);
    const missingAssetNames = computed(() =>
      (project.value?.assets ?? [])
        .filter((asset) => missingAssetIds.value[asset.id])
        .map((asset) => asset.name || asset.path),
    );

    function clearError(): void {
      error.value = null;
    }

    function setError(info: ErrorInfo): void {
      if (info.code === "CANCELLED") {
        return;
      }
      error.value = info;
    }

    function fail(err: unknown): void {
      setError(toErrorInfo(err));
    }

    async function refreshDiagnostics(mode: ValidationMode): Promise<void> {
      const activeWorkspace = workspaceId.value;
      const activeProject = project.value;
      if (!activeWorkspace || !activeProject) {
        return;
      }
      const request: ValidateProjectRequest = { snapshot: cloneJson(activeProject), mode };
      try {
        const result = await bridge.validateProject(request);
        if (workspaceId.value === activeWorkspace) {
          diagnostics.value = result;
          diagnosticsMode.value = mode;
        }
      } catch (err) {
        fail(err);
      }
    }

    async function resolveAssetHandle(assetId: string): Promise<void> {
      const activeWorkspace = workspaceId.value;
      if (!activeWorkspace) {
        return;
      }
      try {
        const handle = await bridge.resolveAsset(activeWorkspace, assetId);
        if (workspaceId.value !== activeWorkspace) {
          return;
        }
        assetHandles.value = { ...assetHandles.value, [assetId]: handle };
        if (missingAssetIds.value[assetId]) {
          const nextMissing = { ...missingAssetIds.value };
          delete nextMissing[assetId];
          missingAssetIds.value = nextMissing;
        }
      } catch (err) {
        if (workspaceId.value !== activeWorkspace) {
          return;
        }
        if (err instanceof BridgeError && err.code === "MISSING_ASSET") {
          missingAssetIds.value = { ...missingAssetIds.value, [assetId]: true };
          return;
        }
        fail(err);
      }
    }

    async function resolveAllAssets(assets: Asset[]): Promise<void> {
      await Promise.all(assets.map((asset) => resolveAssetHandle(asset.id)));
    }

    async function adoptSession(next: Session, missingReport: string[] = []): Promise<void> {
      const previous = workspaceId.value;
      workspaceId.value = next.workspaceId;
      revision.value = next.revision;
      project.value = cloneJson(next.project);
      savedProject.value = cloneJson(next.project);
      savedAt.value = null;
      error.value = null;
      diagnostics.value = [];
      diagnosticsMode.value = "draft";
      lastMessage.value = "";
      importMissing.value = [...missingReport];
      past.value = [];
      future.value = [];
      assetHandles.value = {};
      missingAssetIds.value = {};
      if (previous && previous !== next.workspaceId) {
        try {
          await bridge.closeProject(previous);
        } catch (err) {
          fail(err);
        }
      }
      await resolveAllAssets(project.value.assets ?? []);
      await refreshDiagnostics("draft");
    }

    async function createProject(request: CreateProjectRequest): Promise<boolean> {
      if (busy.value) {
        return false;
      }
      busy.value = true;
      clearError();
      try {
        const next = await bridge.createProject(request);
        await adoptSession(next);
        return true;
      } catch (err) {
        fail(err);
        return false;
      } finally {
        busy.value = false;
      }
    }

    async function openProject(): Promise<boolean> {
      if (busy.value) {
        return false;
      }
      busy.value = true;
      clearError();
      try {
        const next = await bridge.openProject();
        await adoptSession(next);
        return true;
      } catch (err) {
        fail(err);
        return false;
      } finally {
        busy.value = false;
      }
    }

    async function importProjectJSON(): Promise<boolean> {
      if (busy.value) {
        return false;
      }
      busy.value = true;
      clearError();
      try {
        const result = await bridge.importProjectJSON();
        await adoptSession(result.session, result.missingAssets);
        lastMessage.value =
          result.missingAssets.length > 0
            ? `Imported with ${result.missingAssets.length} missing asset${result.missingAssets.length === 1 ? "" : "s"}`
            : "Imported project JSON";
        return true;
      } catch (err) {
        fail(err);
        return false;
      } finally {
        busy.value = false;
      }
    }

    async function reloadProject(): Promise<boolean> {
      if (!workspaceId.value || busy.value) {
        return false;
      }
      busy.value = true;
      clearError();
      try {
        const next = await bridge.reloadProject(workspaceId.value);
        await adoptSession(next);
        lastMessage.value = "Reloaded from disk";
        return true;
      } catch (err) {
        fail(err);
        return false;
      } finally {
        busy.value = false;
      }
    }

    async function save(): Promise<boolean> {
      const activeWorkspace = workspaceId.value;
      const activeRevision = revision.value;
      const activeProject = project.value;
      if (!activeWorkspace || !activeRevision || !activeProject || busy.value) {
        return false;
      }
      busy.value = true;
      clearError();
      const snapshot = cloneJson(activeProject);
      try {
        const result: SaveResult = await bridge.saveProject({
          workspaceId: activeWorkspace,
          expectedRevision: activeRevision,
          snapshot,
        });
        if (workspaceId.value === activeWorkspace) {
          revision.value = result.revision;
          savedAt.value = result.savedAt;
          savedProject.value = cloneJson(snapshot);
          lastMessage.value = "Saved";
        }
        return true;
      } catch (err) {
        fail(err);
        return false;
      } finally {
        busy.value = false;
      }
    }

    async function exportProjectJSON(): Promise<ExportResult | null> {
      const activeWorkspace = workspaceId.value;
      const activeProject = project.value;
      if (!activeWorkspace || !activeProject || busy.value) {
        return null;
      }
      busy.value = true;
      clearError();
      try {
        const result = await bridge.exportProjectJSON(activeWorkspace, cloneJson(activeProject));
        const count = result.dependencies.length;
        lastMessage.value =
          count > 0
            ? `Exported ${result.fileName} · ${count} asset dependenc${count === 1 ? "y" : "ies"}`
            : `Exported ${result.fileName}`;
        return result;
      } catch (err) {
        fail(err);
        return null;
      } finally {
        busy.value = false;
      }
    }

    async function close(): Promise<boolean> {
      const activeWorkspace = workspaceId.value;
      if (!activeWorkspace || busy.value) {
        return false;
      }
      busy.value = true;
      clearError();
      try {
        await bridge.closeProject(activeWorkspace);
        workspaceId.value = null;
        revision.value = null;
        project.value = null;
        savedProject.value = null;
        past.value = [];
        future.value = [];
        diagnostics.value = [];
        savedAt.value = null;
        lastMessage.value = "";
        assetHandles.value = {};
        missingAssetIds.value = {};
        importMissing.value = [];
        return true;
      } catch (err) {
        fail(err);
        return false;
      } finally {
        busy.value = false;
      }
    }

    function applyCommand(command: (current: Project) => Project): boolean {
      const current = project.value;
      if (!current) {
        return false;
      }
      let next: Project;
      try {
        next = command(current);
      } catch (err) {
        fail(err);
        return false;
      }
      if (jsonEqual(current, next)) {
        return false;
      }
      past.value = [...past.value.slice(-(HISTORY_LIMIT - 1)), cloneJson(current)];
      future.value = [];
      project.value = next;
      if (error.value && error.value.code !== "CONFLICT") {
        clearError();
      }
      void refreshDiagnostics(diagnosticsMode.value);
      return true;
    }

    function undo(): boolean {
      const current = project.value;
      const previous = past.value[past.value.length - 1];
      if (!current || !previous) {
        return false;
      }
      past.value = past.value.slice(0, -1);
      future.value = [cloneJson(current), ...future.value];
      project.value = previous;
      if (error.value && error.value.code !== "CONFLICT") {
        clearError();
      }
      void refreshDiagnostics(diagnosticsMode.value);
      return true;
    }

    function redo(): boolean {
      const current = project.value;
      const next = future.value[0];
      if (!current || !next) {
        return false;
      }
      future.value = future.value.slice(1);
      past.value = [...past.value, cloneJson(current)];
      project.value = next;
      if (error.value && error.value.code !== "CONFLICT") {
        clearError();
      }
      void refreshDiagnostics(diagnosticsMode.value);
      return true;
    }

    async function validate(mode: ValidationMode = "draft"): Promise<void> {
      clearError();
      await refreshDiagnostics(mode);
    }

    function renameProject(name: string): boolean {
      return applyCommand((current) => commands.renameProject(current, name));
    }

    function renameScene(sceneId: string, name: string): boolean {
      return applyCommand((current) => commands.renameScene(current, sceneId, name));
    }

    function addScene(): string | null {
      const sceneId = newId();
      const enterNodeId = newId();
      const ok = applyCommand((current) => commands.addScene(current, sceneId, enterNodeId));
      return ok ? sceneId : null;
    }

    function createElement(sceneId: string, kind: ElementKind): Element | null {
      const elementId = newId();
      let created: Element | null = null;
      applyCommand((current) => {
        const result = commands.createElement(current, sceneId, kind, elementId);
        created = result.element;
        return result.project;
      });
      return created;
    }

    function duplicateElement(sceneId: string, elementId: string): Element | null {
      const copyId = newId();
      let created: Element | null = null;
      applyCommand((current) => {
        const result = commands.duplicateElement(current, sceneId, elementId, copyId);
        created = result.element;
        return result.project;
      });
      return created;
    }

    function addDialogueLine(sceneId: string): boolean {
      const nodeId = newId();
      return applyCommand((current) => commands.addDialogueLine(current, sceneId, nodeId));
    }

    async function importAssetRaw(): Promise<Asset | null> {
      const activeWorkspace = workspaceId.value;
      if (!activeWorkspace || busy.value) {
        return null;
      }
      busy.value = true;
      clearError();
      try {
        const asset = await bridge.importAsset(activeWorkspace);
        return asset;
      } catch (err) {
        fail(err);
        return null;
      } finally {
        busy.value = false;
      }
    }

    async function importImageForElement(sceneId: string, elementId: string): Promise<boolean> {
      const asset = await importAssetRaw();
      if (!asset) {
        return false;
      }
      if (asset.kind !== "image") {
        setError({ code: "UNSUPPORTED_MEDIA", message: "Choose a PNG, JPG, WebP or GIF image file.", retryable: false });
        return false;
      }
      const ok = applyCommand((current) => {
        const scene = (current.scenes ?? []).find((candidate) => candidate.id === sceneId);
        const element = (scene?.elements ?? []).find((candidate) => candidate.id === elementId);
        if (!element) {
          throw new CommandError("The selected element no longer exists.", "elementId");
        }
        const props = { ...(element.props ?? {}), assetId: asset.id };
        return commands.updateElement(commands.addAsset(current, asset), sceneId, elementId, { props });
      });
      if (ok) {
        await resolveAssetHandle(asset.id);
        lastMessage.value = `Imported ${asset.name}`;
      }
      return ok;
    }

    async function importDialogueSkin(): Promise<boolean> {
      const asset = await importAssetRaw();
      if (!asset) {
        return false;
      }
      if (asset.kind !== "image") {
        setError({ code: "UNSUPPORTED_MEDIA", message: "Choose a PNG, JPG, WebP or GIF image file for the dialogue box.", retryable: false });
        return false;
      }
      const ok = applyCommand((current) =>
        commands.updateDialogueStyle(commands.addAsset(current, asset), { boxAssetId: asset.id }),
      );
      if (ok) {
        await resolveAssetHandle(asset.id);
        lastMessage.value = `Imported ${asset.name}`;
      }
      return ok;
    }

    async function importDialogueFont(): Promise<boolean> {
      const asset = await importAssetRaw();
      if (!asset) {
        return false;
      }
      if (asset.kind !== "font") {
        setError({ code: "UNSUPPORTED_MEDIA", message: "Choose a TrueType (.ttf) font file.", retryable: false });
        return false;
      }
      const ok = applyCommand((current) =>
        commands.updateDialogueStyle(commands.addAsset(current, asset), { fontAssetId: asset.id }),
      );
      if (ok) {
        await resolveAssetHandle(asset.id);
        lastMessage.value = `Imported ${asset.name}`;
      }
      return ok;
    }

    async function relinkAssetFlow(oldAssetId: string): Promise<boolean> {
      const existing = (project.value?.assets ?? []).find((asset) => asset.id === oldAssetId);
      if (!existing) {
        setError({ code: "MISSING_ASSET", message: "The asset is not part of this project.", fieldPath: "assetId", entityId: oldAssetId, retryable: false });
        return false;
      }
      const replacement = await importAssetRaw();
      if (!replacement) {
        return false;
      }
      if (replacement.kind !== existing.kind) {
        setError({
          code: "UNSUPPORTED_MEDIA",
          message: `Choose a ${existing.kind} file to relink this asset.`,
          retryable: false,
        });
        return false;
      }
      const ok = applyCommand((current) => commands.relinkAsset(current, oldAssetId, replacement));
      if (ok) {
        await resolveAssetHandle(replacement.id);
        lastMessage.value = `Relinked ${replacement.name}`;
      }
      return ok;
    }

    function dismissError(): void {
      clearError();
    }

    function dismissImportMissing(): void {
      importMissing.value = [];
    }

    return {
      workspaceId,
      revision,
      session,
      project,
      savedProject,
      dirty,
      past,
      future,
      canUndo,
      canRedo,
      busy,
      error,
      diagnostics,
      diagnosticsMode,
      savedAt,
      lastMessage,
      assetHandles,
      missingAssetIds,
      missingAssetNames,
      importMissing,
      createProject,
      openProject,
      importProjectJSON,
      reloadProject,
      save,
      exportProjectJSON,
      close,
      applyCommand,
      undo,
      redo,
      validate,
      refreshDiagnostics,
      renameProject,
      renameScene,
      addScene,
      createElement,
      duplicateElement,
      addDialogueLine,
      importAssetRaw,
      importImageForElement,
      importDialogueSkin,
      importDialogueFont,
      relinkAssetFlow,
      dismissError,
      dismissImportMissing,
    };
  });
}
