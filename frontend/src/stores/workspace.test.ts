import { createPinia, setActivePinia } from "pinia";
import { beforeEach, describe, expect, it } from "vitest";

import type {
  CreateProjectRequest,
  SaveProjectRequest,
  Session,
  ValidateProjectRequest,
} from "../../bindings/scenekit/internal/application";
import type { Asset, Diagnostic, Project } from "../../bindings/scenekit/internal/project";
import { BridgeError, type ExportResult, type ImportProjectResult, type SaveResult, type SceneKitBridge } from "../bridge/types";
import { createWorkspaceStore, HISTORY_LIMIT } from "./workspace";

function makeProject(name = "Sample", options: { withImage?: boolean; withDialogueNode?: boolean } = {}): Project {
  const elements = options.withImage
    ? [
        {
          id: "img1",
          kind: "image",
          name: "Image 1",
          x: 100,
          y: 100,
          width: 400,
          height: 300,
          visible: true,
          locked: false,
          opacity: 1,
          props: { fit: "contain", assetId: "a1" },
        },
      ]
    : [];
  const nodes = [
    { id: "enter1", kind: "enter", x: 0, y: 0, data: {} },
    ...(options.withDialogueNode
      ? [{ id: "line1", kind: "dialogue", x: 0, y: 0, data: { speaker: "Mika", text: "Hello {hasKey}." } }]
      : []),
  ];
  return {
    schemaVersion: 2,
    id: "project-1",
    name,
    resolution: { width: 1920, height: 1080 },
    assets: [],
    variables: [{ id: "key", name: "hasKey", type: "bool", initial: false }],
    scenes: [
      {
        id: "scene-1",
        name: "Scene 1",
        variables: [],
        elements,
        exits: [],
        graph: { nodes, edges: [] },
      },
    ],
    story: {
      startId: "visit-1",
      nodes: [{ id: "visit-1", kind: "visit", x: 0, y: 0, data: { sceneId: "scene-1" } }],
      edges: [],
    },
  };
}

function makeSession(overrides: Partial<Session> = {}): Session {
  return {
    workspaceId: "ws-1",
    revision: "sha256:aaa",
    project: makeProject(),
    ...overrides,
  };
}

const draftWarning: Diagnostic = {
  severity: "warning",
  code: "missing_output",
  message: 'Node "enter1" (enter) needs a connection for output "next".',
  entityId: "enter1",
  fieldPath: "scenes[0].graph.nodes[0]",
};

const imageAsset: Asset = {
  id: "asset-new",
  name: "portrait.png",
  kind: "image",
  path: "assets/images/asset-new.png",
  mime: "image/png",
  sizeBytes: 100,
};

class FakeBridge implements SceneKitBridge {
  createHandler: (request: CreateProjectRequest) => Promise<Session>;
  openHandler: () => Promise<Session>;
  reloadHandler: (workspaceId: string) => Promise<Session>;
  validateHandler: (request: ValidateProjectRequest) => Promise<Diagnostic[]>;
  saveHandler: (request: SaveProjectRequest) => Promise<SaveResult>;
  importAssetHandler: (workspaceId: string) => Promise<Asset>;
  resolveAssetHandler: (workspaceId: string, assetId: string) => Promise<string>;
  exportHandler: (workspaceId: string, snapshot: Project) => Promise<ExportResult>;
  importProjectHandler: () => Promise<ImportProjectResult>;
  closeHandler: (workspaceId: string) => Promise<void>;

  readonly createCalls: CreateProjectRequest[] = [];
  readonly validateCalls: ValidateProjectRequest[] = [];
  readonly saveCalls: SaveProjectRequest[] = [];
  readonly closeCalls: string[] = [];
  readonly resolveCalls: { workspaceId: string; assetId: string }[] = [];
  readonly importAssetCalls: string[] = [];

  constructor() {
    this.createHandler = async (request) => makeSession({ project: makeProject(request.name) });
    this.openHandler = async () => makeSession({ workspaceId: "ws-2", revision: "sha256:bbb", project: makeProject("Opened") });
    this.reloadHandler = async (workspaceId) =>
      makeSession({ workspaceId, revision: "sha256:reloaded", project: makeProject("Reloaded") });
    this.validateHandler = async () => [draftWarning];
    this.saveHandler = async () => ({ revision: "sha256:new", savedAt: "2026-01-02T03:04:05Z" });
    this.importAssetHandler = async () => ({ ...imageAsset });
    this.resolveAssetHandler = async (workspaceId, assetId) => `/scenekit-assets/${workspaceId}/${assetId}`;
    this.exportHandler = async () => ({ fileName: "Sample.json", dependencies: ["assets/images/a.png"] });
    this.importProjectHandler = async () => ({
      session: makeSession({ workspaceId: "ws-3", revision: "sha256:ccc", project: makeProject("Imported") }),
      missingAssets: [],
    });
    this.closeHandler = async () => undefined;
  }

  createProject(request: CreateProjectRequest): Promise<Session> {
    this.createCalls.push(request);
    return this.createHandler(request);
  }

  openProject(): Promise<Session> {
    return this.openHandler();
  }

  reloadProject(workspaceId: string): Promise<Session> {
    return this.reloadHandler(workspaceId);
  }

  validateProject(request: ValidateProjectRequest): Promise<Diagnostic[]> {
    this.validateCalls.push(request);
    return this.validateHandler(request);
  }

  saveProject(request: SaveProjectRequest): Promise<SaveResult> {
    this.saveCalls.push(request);
    return this.saveHandler(request);
  }

  importAsset(workspaceId: string): Promise<Asset> {
    this.importAssetCalls.push(workspaceId);
    return this.importAssetHandler(workspaceId);
  }

  resolveAsset(workspaceId: string, assetId: string): Promise<string> {
    this.resolveCalls.push({ workspaceId, assetId });
    return this.resolveAssetHandler(workspaceId, assetId);
  }

  exportProjectJSON(workspaceId: string, snapshot: Project): Promise<ExportResult> {
    return this.exportHandler(workspaceId, snapshot);
  }

  importProjectJSON(): Promise<ImportProjectResult> {
    return this.importProjectHandler();
  }

  closeProject(workspaceId: string): Promise<void> {
    this.closeCalls.push(workspaceId);
    return this.closeHandler(workspaceId);
  }
}

function bridgeError(code: string, message: string, extra: Partial<{ fieldPath: string; entityId: string }> = {}): BridgeError {
  return new BridgeError({ code, message, retryable: false, ...extra });
}

describe("workspace document store", () => {
  let bridge: FakeBridge;
  let nextId: number;

  beforeEach(() => {
    setActivePinia(createPinia());
    bridge = new FakeBridge();
    nextId = 1;
  });

  function store() {
    return createWorkspaceStore(bridge, "workspace-test", () => `gen-${nextId++}`)();
  }

  it("creates a project, resolves assets and refreshes draft diagnostics", async () => {
    const project = makeProject("Story");
    project.assets = [{ id: "a1", name: "pic.png", kind: "image", path: "assets/images/a1.png", mime: "image/png", sizeBytes: 10 }];
    bridge.createHandler = async () => makeSession({ project });

    const workspace = store();
    const ok = await workspace.createProject({ name: "Story", resolution: { width: 1280, height: 720 } });

    expect(ok).toBe(true);
    expect(workspace.workspaceId).toBe("ws-1");
    expect(workspace.revision).toBe("sha256:aaa");
    expect(workspace.dirty).toBe(false);
    expect(workspace.error).toBeNull();
    expect(workspace.busy).toBe(false);
    expect(workspace.diagnostics).toEqual([draftWarning]);
    expect(workspace.assetHandles["a1"]).toBe("/scenekit-assets/ws-1/a1");
    expect(bridge.resolveCalls).toEqual([{ workspaceId: "ws-1", assetId: "a1" }]);
    expect(bridge.createCalls).toEqual([{ name: "Story", resolution: { width: 1280, height: 720 } }]);
  });

  it("marks missing asset files without failing the session", async () => {
    const project = makeProject("Story");
    project.assets = [{ id: "a1", name: "pic.png", kind: "image", path: "assets/images/a1.png", mime: "image/png", sizeBytes: 10 }];
    bridge.createHandler = async () => makeSession({ project });
    bridge.resolveAssetHandler = async () => {
      throw bridgeError("MISSING_ASSET", "The asset file is missing or unavailable.");
    };

    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    expect(workspace.assetHandles["a1"]).toBeUndefined();
    expect(workspace.missingAssetIds["a1"]).toBe(true);
    expect(workspace.missingAssetNames).toEqual(["pic.png"]);
    expect(workspace.error).toBeNull();
  });

  it("treats cancellation as a normal outcome", async () => {
    bridge.createHandler = async () => {
      throw bridgeError("CANCELLED", "Cancelled.");
    };
    const workspace = store();
    const ok = await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    expect(ok).toBe(false);
    expect(workspace.project).toBeNull();
    expect(workspace.error).toBeNull();
    expect(workspace.busy).toBe(false);
  });

  it("keeps an existing session when opening a replacement fails", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    bridge.openHandler = async () => {
      throw bridgeError("INVALID_PROJECT", "Project file is invalid.", { fieldPath: "name" });
    };
    const ok = await workspace.openProject();

    expect(ok).toBe(false);
    expect(workspace.workspaceId).toBe("ws-1");
    expect(workspace.project?.name).toBe("Story");
    expect(workspace.error).toMatchObject({ code: "INVALID_PROJECT", fieldPath: "name" });
    expect(bridge.closeCalls).toEqual([]);
  });

  it("closes the previous workspace only after a replacement opens", async () => {
    const workspace = store();
    await workspace.createProject({ name: "First", resolution: { width: 1920, height: 1080 } });

    const ok = await workspace.openProject();

    expect(ok).toBe(true);
    expect(workspace.workspaceId).toBe("ws-2");
    expect(workspace.project?.name).toBe("Opened");
    expect(bridge.closeCalls).toEqual(["ws-1"]);
  });

  it("tracks dirty state against the saved checkpoint and clears it by undo", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    expect(workspace.dirty).toBe(false);
    expect(workspace.canUndo).toBe(false);
    expect(workspace.renameProject("  Renamed Story  ")).toBe(true);
    expect(workspace.project?.name).toBe("Renamed Story");
    expect(workspace.dirty).toBe(true);
    expect(workspace.canUndo).toBe(true);

    expect(workspace.renameProject("Renamed Story")).toBe(false);
    expect(workspace.canUndo).toBe(true);
    expect(workspace.past).toHaveLength(1);

    expect(workspace.undo()).toBe(true);
    expect(workspace.project?.name).toBe("Story");
    expect(workspace.dirty).toBe(false);
    expect(workspace.canRedo).toBe(true);

    expect(workspace.redo()).toBe(true);
    expect(workspace.project?.name).toBe("Renamed Story");
    expect(workspace.dirty).toBe(true);

    expect(workspace.undo()).toBe(true);
    expect(workspace.renameProject("New Branch")).toBe(true);
    expect(workspace.canRedo).toBe(false);
  });

  it("rejects invalid commands without changing data or history", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    expect(workspace.renameProject("   ")).toBe(false);
    expect(workspace.project?.name).toBe("Story");
    expect(workspace.dirty).toBe(false);
    expect(workspace.past).toHaveLength(0);
    expect(workspace.error).toMatchObject({ code: "INVALID_PROJECT", fieldPath: "name" });
  });

  it("saves the snapshot and updates the checkpoint and revision", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    workspace.renameProject("Renamed Story");

    const saved = await workspace.save();

    expect(saved).toBe(true);
    expect(workspace.dirty).toBe(false);
    expect(workspace.revision).toBe("sha256:new");
    expect(workspace.savedAt).toBe("2026-01-02T03:04:05Z");
    expect(workspace.lastMessage).toBe("Saved");
    expect(bridge.saveCalls).toHaveLength(1);
    expect(bridge.saveCalls[0]).toMatchObject({ workspaceId: "ws-1", expectedRevision: "sha256:aaa" });
    expect(bridge.saveCalls[0].snapshot.name).toBe("Renamed Story");

    // Undo after save returns to the previous name and becomes dirty again.
    workspace.undo();
    expect(workspace.project?.name).toBe("Story");
    expect(workspace.dirty).toBe(true);
    workspace.redo();
    expect(workspace.dirty).toBe(false);
  });

  it("keeps the document dirty and shows CONFLICT when saving fails", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    workspace.renameProject("Edited");
    bridge.saveHandler = async () => {
      throw bridgeError("CONFLICT", "The project file changed on disk since it was opened.");
    };

    const saved = await workspace.save();

    expect(saved).toBe(false);
    expect(workspace.dirty).toBe(true);
    expect(workspace.revision).toBe("sha256:aaa");
    expect(workspace.error).toMatchObject({ code: "CONFLICT", retryable: false });
    expect(workspace.busy).toBe(false);

    // A subsequent local edit does not clear the conflict.
    workspace.renameProject("Still Editing");
    expect(workspace.error?.code).toBe("CONFLICT");
  });

  it("does not clear dirty state when an edit lands while a save is in flight", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    workspace.renameProject("First Edit");

    let resolveSave: (result: SaveResult) => void = () => undefined;
    bridge.saveHandler = () =>
      new Promise<SaveResult>((resolve) => {
        resolveSave = resolve;
      });

    const savePromise = workspace.save();
    expect(workspace.busy).toBe(true);
    workspace.renameProject("Second Edit");
    resolveSave({ revision: "sha256:new", savedAt: "2026-01-02T03:04:05Z" });
    expect(await savePromise).toBe(true);

    expect(workspace.revision).toBe("sha256:new");
    expect(workspace.project?.name).toBe("Second Edit");
    expect(workspace.dirty).toBe(true);
    expect(workspace.busy).toBe(false);
  });

  it("bounds undo history", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    for (let i = 0; i < HISTORY_LIMIT + 5; i += 1) {
      workspace.renameProject(`Name ${i}`);
    }
    expect(workspace.past).toHaveLength(HISTORY_LIMIT);
  });

  it("creates and duplicates elements through commands with generated IDs", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    const created = workspace.createElement("scene-1", "text");
    expect(created?.id).toBe("gen-1");
    expect(workspace.project?.scenes?.[0].elements).toHaveLength(1);
    expect(workspace.canUndo).toBe(true);

    const copy = workspace.duplicateElement("scene-1", "gen-1");
    expect(copy?.id).toBe("gen-2");
    expect(workspace.project?.scenes?.[0].elements).toHaveLength(2);
    expect(workspace.project?.scenes?.[0].elements?.[1].x).toBe(created!.x + 24);
  });

  it("imports an image into an element in one undoable step and resolves its handle", async () => {
    const project = makeProject("Story", { withImage: true });
    bridge.createHandler = async () => makeSession({ project });
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    const pastBefore = workspace.past.length;

    const ok = await workspace.importImageForElement("scene-1", "img1");

    expect(ok).toBe(true);
    expect(workspace.project?.assets).toHaveLength(1);
    expect(workspace.project?.scenes?.[0].elements?.[0].props?.assetId).toBe("asset-new");
    expect(workspace.project?.scenes?.[0].elements?.[0].props?.fit).toBe("contain");
    expect(workspace.past).toHaveLength(pastBefore + 1);
    expect(workspace.assetHandles["asset-new"]).toBe("/scenekit-assets/ws-1/asset-new");
  });

  it("rejects importing the wrong media kind without adding an asset", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    bridge.importAssetHandler = async () => ({ ...imageAsset, kind: "audio", mime: "audio/mpeg", path: "assets/audio/asset-new.mp3" });

    const ok = await workspace.importDialogueFont();

    expect(ok).toBe(false);
    expect(workspace.project?.assets).toHaveLength(0);
    expect(workspace.error).toMatchObject({ code: "UNSUPPORTED_MEDIA" });
  });

  it("imports dialogue skins and fonts and sets the style references", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    bridge.importAssetHandler = async () => ({
      id: "skin1",
      name: "box.png",
      kind: "image",
      path: "assets/images/skin1.png",
      mime: "image/png",
      sizeBytes: 10,
    });
    expect(await workspace.importDialogueSkin()).toBe(true);
    expect(workspace.project?.dialogueStyle?.boxAssetId).toBe("skin1");

    bridge.importAssetHandler = async () => ({
      id: "font1",
      name: "story.ttf",
      kind: "font",
      path: "assets/fonts/font1.ttf",
      mime: "font/ttf",
      sizeBytes: 20,
    });
    expect(await workspace.importDialogueFont()).toBe(true);
    expect(workspace.project?.dialogueStyle?.fontAssetId).toBe("font1");
    expect(workspace.project?.assets?.map((asset) => asset.id)).toEqual(["skin1", "font1"]);
  });

  it("relinks a missing asset by rewriting references to the new copy", async () => {
    const project = makeProject("Story", { withImage: true });
    project.assets = [{ id: "a1", name: "old.png", kind: "image", path: "assets/images/a1.png", mime: "image/png", sizeBytes: 10 }];
    bridge.createHandler = async () => makeSession({ project });
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    workspace.applyCommand((current) => ({
      ...current,
      dialogueStyle: {
        x: 115,
        y: 734,
        width: 1690,
        height: 281,
        opacity: 0.96,
        visible: true,
        entrance: "rise",
        durationMs: 450,
        boxAssetId: "a1",
      },
    }));

    expect(await workspace.relinkAssetFlow("a1")).toBe(true);

    expect(workspace.project?.assets?.map((asset) => asset.id)).toEqual(["asset-new"]);
    expect(workspace.project?.scenes?.[0].elements?.[0].props?.assetId).toBe("asset-new");
    expect(workspace.project?.dialogueStyle?.boxAssetId).toBe("asset-new");
    expect(workspace.assetHandles["asset-new"]).toBe("/scenekit-assets/ws-1/asset-new");
  });

  it("reloads from disk and resets history and dirty state", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    workspace.renameProject("Unsaved");

    const ok = await workspace.reloadProject();

    expect(ok).toBe(true);
    expect(workspace.project?.name).toBe("Reloaded");
    expect(workspace.revision).toBe("sha256:reloaded");
    expect(workspace.dirty).toBe(false);
    expect(workspace.canUndo).toBe(false);
    expect(workspace.error).toBeNull();
  });

  it("exports the current draft and reports dependencies", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    const result = await workspace.exportProjectJSON();

    expect(result).toEqual({ fileName: "Sample.json", dependencies: ["assets/images/a.png"] });
    expect(workspace.lastMessage).toContain("Sample.json");
    expect(workspace.busy).toBe(false);
  });

  it("imports project JSON with a missing-asset report", async () => {
    bridge.importProjectHandler = async () => ({
      session: makeSession({ workspaceId: "ws-3", revision: "sha256:ccc", project: makeProject("Imported") }),
      missingAssets: ["assets/images/lost.png"],
    });
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    const ok = await workspace.importProjectJSON();

    expect(ok).toBe(true);
    expect(workspace.workspaceId).toBe("ws-3");
    expect(workspace.importMissing).toEqual(["assets/images/lost.png"]);
    expect(workspace.lastMessage).toContain("1 missing asset");
    expect(bridge.closeCalls).toEqual(["ws-1"]);
  });

  it("adds scenes and dialogue lines with generated IDs", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });

    const sceneId = workspace.addScene();
    expect(sceneId).toBe("gen-1");
    expect(workspace.project?.scenes).toHaveLength(2);

    expect(workspace.addDialogueLine("scene-1")).toBe(true);
    const nodes = workspace.project?.scenes?.[0].graph?.nodes ?? [];
    expect(nodes.some((node) => node.kind === "dialogue")).toBe(true);
    expect(workspace.addDialogueLine("scene-1")).toBe(false);
  });

  it("closes the workspace and clears state", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    workspace.renameProject("Edited");

    expect(await workspace.close()).toBe(true);
    expect(bridge.closeCalls).toEqual(["ws-1"]);
    expect(workspace.project).toBeNull();
    expect(workspace.dirty).toBe(false);
    expect(workspace.diagnostics).toEqual([]);
  });

  it("keeps the session when close fails", async () => {
    const workspace = store();
    await workspace.createProject({ name: "Story", resolution: { width: 1920, height: 1080 } });
    bridge.closeHandler = async () => {
      throw bridgeError("IO_ERROR", "Could not release the workspace.");
    };

    expect(await workspace.close()).toBe(false);
    expect(workspace.workspaceId).toBe("ws-1");
    expect(workspace.error?.code).toBe("IO_ERROR");
  });
});
