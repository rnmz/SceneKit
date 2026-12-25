import type { ErrorInfo } from "../../bindings/scenekit/internal/application";
import type { Asset, Diagnostic, Project } from "../../bindings/scenekit/internal/project";
import type {
  CreateProjectRequest,
  SaveProjectRequest,
  Session,
  ValidateProjectRequest,
} from "../../bindings/scenekit/internal/application";

export interface SaveResult {
  revision: string;
  savedAt: string;
}

export interface ExportResult {
  fileName: string;
  dependencies: string[];
}

export interface ImportProjectResult {
  session: Session;
  missingAssets: string[];
}

export interface SceneKitBridge {
  createProject(request: CreateProjectRequest): Promise<Session>;
  openProject(): Promise<Session>;
  reloadProject(workspaceId: string): Promise<Session>;
  validateProject(request: ValidateProjectRequest): Promise<Diagnostic[]>;
  saveProject(request: SaveProjectRequest): Promise<SaveResult>;
  importAsset(workspaceId: string): Promise<Asset>;
  resolveAsset(workspaceId: string, assetId: string): Promise<string>;
  exportProjectJSON(workspaceId: string, snapshot: Project): Promise<ExportResult>;
  importProjectJSON(): Promise<ImportProjectResult>;
  closeProject(workspaceId: string): Promise<void>;
}

/** BridgeError carries the normalized error contract without stack traces. */
export class BridgeError extends Error {
  readonly code: string;
  readonly fieldPath?: string;
  readonly entityId?: string;
  readonly retryable: boolean;

  constructor(info: ErrorInfo) {
    super(info.message);
    this.name = "BridgeError";
    this.code = info.code;
    this.fieldPath = info.fieldPath;
    this.entityId = info.entityId;
    this.retryable = info.retryable;
  }
}

export function bridgeErrorFromInfo(info: ErrorInfo): BridgeError {
  return new BridgeError(info);
}

export function normalizeBridgeFailure(error: unknown): BridgeError {
  if (error instanceof BridgeError) {
    return error;
  }
  return new BridgeError({
    code: "IO_ERROR",
    message: "The desktop bridge request failed.",
    retryable: true,
  });
}

/** Unwraps a response envelope, throwing the normalized bridge error. */
export function unwrapEnvelope<T extends { error?: ErrorInfo | null }>(response: T): T {
  if (response.error) {
    throw bridgeErrorFromInfo(response.error);
  }
  return response;
}

export type { Asset, Diagnostic, Project, Session };
