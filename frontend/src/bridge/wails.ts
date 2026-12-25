import { WorkspaceService } from "../../bindings/scenekit/internal/desktop";
import type { ErrorInfo, Session } from "../../bindings/scenekit/internal/application";
import {
  BridgeError,
  normalizeBridgeFailure,
  unwrapEnvelope,
  type SceneKitBridge,
} from "./types";

async function call<T extends { error?: ErrorInfo | null }>(operation: () => Promise<T>): Promise<T> {
  let response: T;
  try {
    response = await operation();
  } catch (error) {
    throw normalizeBridgeFailure(error);
  }
  return unwrapEnvelope(response);
}

function requireSession(response: { session?: Session | null }): Session {
  if (!response.session) {
    throw new BridgeError({
      code: "IO_ERROR",
      message: "The desktop bridge returned no project session.",
      retryable: false,
    });
  }
  return response.session;
}

/** Creates the production adapter around Wails-generated bindings. */
export function createWailsBridge(): SceneKitBridge {
  return {
    async createProject(request) {
      const response = await call(() => WorkspaceService.CreateProject(request));
      return requireSession(response);
    },

    async openProject() {
      const response = await call(() => WorkspaceService.OpenProject());
      return requireSession(response);
    },

    async reloadProject(workspaceId) {
      const response = await call(() => WorkspaceService.ReloadProject({ workspaceId }));
      return requireSession(response);
    },

    async validateProject(request) {
      const response = await call(() => WorkspaceService.ValidateProject(request));
      return response.diagnostics ?? [];
    },

    async saveProject(request) {
      const response = await call(() => WorkspaceService.SaveProject(request));
      if (response.revision === undefined || response.savedAt === undefined) {
        throw new BridgeError({
          code: "IO_ERROR",
          message: "The desktop bridge returned no saved revision.",
          retryable: false,
        });
      }
      return { revision: response.revision, savedAt: response.savedAt };
    },

    async importAsset(workspaceId) {
      const response = await call(() => WorkspaceService.ImportAsset({ workspaceId }));
      if (!response.asset) {
        throw new BridgeError({
          code: "IO_ERROR",
          message: "The desktop bridge returned no asset metadata.",
          retryable: false,
        });
      }
      return response.asset;
    },

    async resolveAsset(workspaceId, assetId) {
      const response = await call(() => WorkspaceService.ResolveAsset({ workspaceId, assetId }));
      if (!response.handle) {
        throw new BridgeError({
          code: "MISSING_ASSET",
          message: "The asset file is missing or unavailable.",
          fieldPath: "assetId",
          entityId: assetId,
          retryable: false,
        });
      }
      return response.handle;
    },

    async exportProjectJSON(workspaceId, snapshot) {
      const response = await call(() => WorkspaceService.ExportProjectJSON({ workspaceId, snapshot }));
      if (!response.fileName) {
        throw new BridgeError({
          code: "IO_ERROR",
          message: "The desktop bridge returned no exported file name.",
          retryable: false,
        });
      }
      return { fileName: response.fileName, dependencies: response.dependencies ?? [] };
    },

    async importProjectJSON() {
      const response = await call(() => WorkspaceService.ImportProjectJSON());
      return {
        session: requireSession(response),
        missingAssets: response.missingAssets ?? [],
      };
    },

    async closeProject(workspaceId) {
      await call(() => WorkspaceService.CloseProject({ workspaceId }));
    },
  };
}
