import { describe, expect, it } from "vitest";

import type { Asset, Project, Scene } from "../../bindings/scenekit/internal/project";
import * as commands from "./commands";
import { CommandError } from "./commands";
import { defaultDialogueStyle, dialogueLine, dialoguePercent, effectiveDialogueStyle, percentToLogical } from "./dialogue";
import { defaultElement, elementDependentNodes, validateDialogueStyleDraft, validateElementDraft } from "./elements";
import { cloneJson, jsonEqual } from "./json";

function sampleProject(): Project {
  return {
    schemaVersion: 2,
    id: "project-1",
    name: "Story",
    resolution: { width: 1920, height: 1080 },
    assets: [{ id: "a1", name: "box.png", kind: "image", path: "assets/images/a1.png", mime: "image/png", sizeBytes: 10 }],
    variables: [{ id: "v1", name: "hasKey", type: "bool", initial: false }],
    scenes: [
      {
        id: "s1",
        name: "Scene 1",
        variables: [],
        elements: [
          {
            id: "e1",
            kind: "text",
            name: "Title",
            x: 100,
            y: 100,
            width: 400,
            height: 80,
            visible: true,
            locked: false,
            opacity: 1,
            props: { text: "Hello {hasKey}", fontSize: 48, color: "#302923" },
          },
          {
            id: "e2",
            kind: "image",
            name: "Pic",
            x: 200,
            y: 200,
            width: 300,
            height: 200,
            visible: true,
            locked: false,
            opacity: 1,
            props: { fit: "contain", assetId: "a1" },
          },
        ],
        exits: [],
        graph: {
          nodes: [
            { id: "n1", kind: "enter", x: 0, y: 0, data: {} },
            { id: "n2", kind: "show", x: 0, y: 0, data: { elementId: "e1" } },
          ],
          edges: [{ id: "edge1", from: "n1", port: "next", to: "n2" }],
        },
      },
    ],
    story: {
      startId: "visit",
      nodes: [{ id: "visit", kind: "visit", x: 0, y: 0, data: { sceneId: "s1" } }],
      edges: [],
    },
  };
}

function sceneOf(project: Project): Scene {
  return project.scenes![0];
}

describe("dialogue helpers", () => {
  it("matches the Go default dialogue style", () => {
    const style = defaultDialogueStyle({ width: 1920, height: 1080 });
    expect(style).toEqual({
      x: 115,
      y: 734,
      width: 1690,
      height: 281,
      opacity: 0.96,
      visible: true,
      entrance: "rise",
      durationMs: 450,
    });
    expect(effectiveDialogueStyle(undefined, { width: 1920, height: 1080 })).toEqual(style);
    expect(effectiveDialogueStyle({ ...style, entrance: "fade", durationMs: 600 }, { width: 1920, height: 1080 })).toMatchObject({
      x: 115,
      entrance: "fade",
      durationMs: 600,
    });
  });

  it("converts between logical pixels and percentages", () => {
    expect(dialoguePercent(115, 1920)).toBe(6);
    expect(percentToLogical(6, 1920)).toBe(115);
    expect(percentToLogical(dialoguePercent(281, 1080), 1080)).toBe(281);
  });

  it("finds the first dialogue node for Studio content editing", () => {
    const project = sampleProject();
    expect(dialogueLine(sceneOf(project)).nodeId).toBeNull();
    const updated = commands.addDialogueLine(project, "s1", "line-1");
    expect(dialogueLine(sceneOf(updated))).toEqual({ nodeId: "line-1", speaker: "", text: "" });
  });
});

describe("element defaults and validation", () => {
  it("creates valid defaults for all four kinds", () => {
    const project = sampleProject();
    for (const kind of ["text", "image", "button", "panel"] as const) {
      const element = defaultElement(kind, `new-${kind}`, 1, project.resolution);
      expect(validateElementDraft(element, project, sceneOf(project))).toBeNull();
    }
  });

  it("rejects invalid geometry, colors, placeholders and asset references", () => {
    const project = sampleProject();
    const scene = sceneOf(project);
    const base = scene.elements![0];
    expect(validateElementDraft({ ...base, width: 0 }, project, scene)?.fieldPath).toBe("width");
    expect(validateElementDraft({ ...base, opacity: 2 }, project, scene)?.fieldPath).toBe("opacity");
    expect(validateElementDraft({ ...base, props: { ...base.props, color: "red" } }, project, scene)?.fieldPath).toBe("props.color");
    expect(validateElementDraft({ ...base, props: { ...base.props, text: "Hi {missing}" } }, project, scene)?.fieldPath).toBe("props.text");
    const image = scene.elements![1];
    expect(validateElementDraft({ ...image, props: { fit: "contain", assetId: "missing" } }, project, scene)?.fieldPath).toBe("props.assetId");
    expect(validateElementDraft({ ...image, props: { fit: "stretch" } }, project, scene)?.fieldPath).toBe("props.fit");
    expect(validateElementDraft({ ...image, props: { fit: "contain", extra: 1 } }, project, scene)?.fieldPath).toBe("props");
  });

  it("validates dialogue styles including skin and font references", () => {
    const project = sampleProject();
    const style = defaultDialogueStyle(project.resolution);
    expect(validateDialogueStyleDraft(style, project)).toBeNull();
    expect(validateDialogueStyleDraft({ ...style, entrance: "wobble" }, project)?.fieldPath).toBe("dialogueStyle.entrance");
    expect(validateDialogueStyleDraft({ ...style, durationMs: 50 }, project)?.fieldPath).toBe("dialogueStyle.durationMs");
    expect(validateDialogueStyleDraft({ ...style, boxAssetId: "missing" }, project)?.fieldPath).toBe("dialogueStyle.boxAssetId");
    expect(validateDialogueStyleDraft({ ...style, fontAssetId: "a1" }, project)?.fieldPath).toBe("dialogueStyle.fontAssetId");
  });

  it("counts graph nodes referencing an element", () => {
    expect(elementDependentNodes(sceneOf(sampleProject()), "e1")).toEqual(["n2"]);
    expect(elementDependentNodes(sceneOf(sampleProject()), "e2")).toEqual([]);
  });
});

describe("project commands", () => {
  it("adds and updates elements without mutating the input project", () => {
    const project = sampleProject();
    const before = cloneJson(project);
    const element = defaultElement("button", "b1", 1, project.resolution);
    const added = commands.addElement(project, "s1", element);
    expect(sceneOf(added).elements).toHaveLength(3);
    expect(project).toEqual(before);

    const updated = commands.updateElement(added, "s1", "b1", { x: 500, y: 600, width: 240, opacity: 0.5 });
    expect(sceneOf(updated).elements![2]).toMatchObject({ x: 500, y: 600, width: 240, opacity: 0.5 });
    expect(added).not.toEqual(updated);
  });

  it("rejects invalid updates and duplicate identifiers", () => {
    const project = sampleProject();
    expect(() => commands.updateElement(project, "s1", "e1", { width: 0 })).toThrow(CommandError);
    expect(() => commands.updateElement(project, "s1", "e1", { props: { text: "x", fontSize: 48, color: "red" } })).toThrow(CommandError);
    expect(() => commands.addElement(project, "s1", defaultElement("panel", "e1", 1, project.resolution))).toThrow(CommandError);
    expect(() => commands.updateElement(project, "s1", "missing", { x: 1 })).toThrow(CommandError);
  });

  it("duplicates elements with fresh IDs and offsets", () => {
    const project = sampleProject();
    const { project: next, element } = commands.duplicateElement(project, "s1", "e1", "copy-1");
    expect(element).toMatchObject({ id: "copy-1", x: 124, y: 124, name: "Title copy" });
    expect(sceneOf(next).elements).toHaveLength(3);
    expect(() => commands.duplicateElement(project, "s1", "e1", "e2")).toThrow(CommandError);
  });

  it("reorders layers and ignores boundary moves", () => {
    const project = sampleProject();
    const up = commands.reorderElement(project, "s1", "e1", "up");
    expect(sceneOf(up).elements!.map((element) => element.id)).toEqual(["e2", "e1"]);
    const down = commands.reorderElement(up, "s1", "e1", "down");
    expect(sceneOf(down).elements!.map((element) => element.id)).toEqual(["e1", "e2"]);
    expect(commands.reorderElement(project, "s1", "e1", "down")).toBe(project);
    expect(commands.reorderElement(project, "s1", "e2", "up")).toBe(project);
  });

  it("deletes an element together with dependent nodes and edges", () => {
    const project = sampleProject();
    const next = commands.deleteElement(project, "s1", "e1");
    const scene = sceneOf(next);
    expect(scene.elements!.map((element) => element.id)).toEqual(["e2"]);
    expect(scene.graph!.nodes!.map((node) => node.id)).toEqual(["n1"]);
    expect(scene.graph!.edges).toEqual([]);
  });

  it("updates dialogue style and clears optional assets", () => {
    const project = sampleProject();
    const styled = commands.updateDialogueStyle(project, {
      x: 10,
      y: 20,
      boxAssetId: "a1",
      entrance: "fade",
      durationMs: 600,
    });
    expect(styled.dialogueStyle).toMatchObject({ x: 10, y: 20, boxAssetId: "a1", entrance: "fade", durationMs: 600 });
    const cleared = commands.updateDialogueStyle(styled, { boxAssetId: "" });
    expect(cleared.dialogueStyle?.boxAssetId).toBeUndefined();
    expect(() => commands.updateDialogueStyle(project, { durationMs: 5000 })).toThrow(CommandError);

    const defaultWithBox = commands.updateDialogueStyle(project, { boxAssetId: "a1" });
    expect(defaultWithBox.dialogueStyle?.boxAssetId).toBe("a1");
    const restored = commands.updateDialogueStyle(defaultWithBox, { boxAssetId: "" });
    expect(restored.dialogueStyle).toBeUndefined();
  });

  it("adds a dialogue line and validates its text placeholders", () => {
    const project = sampleProject();
    const added = commands.addDialogueLine(project, "s1", "line-1");
    expect(dialogueLine(sceneOf(added))).toEqual({ nodeId: "line-1", speaker: "", text: "" });
    const updated = commands.updateDialogueContent(added, "s1", { speaker: "Mika", text: "Key: {hasKey}" });
    expect(dialogueLine(sceneOf(updated))).toEqual({ nodeId: "line-1", speaker: "Mika", text: "Key: {hasKey}" });
    expect(() => commands.updateDialogueContent(added, "s1", { text: "Bad {missing}" })).toThrow(CommandError);
    expect(() => commands.addDialogueLine(added, "s1", "line-2")).toThrow(CommandError);
    expect(() => commands.updateDialogueContent(project, "s1", { text: "No line yet" })).toThrow(CommandError);
  });

  it("relinks an asset by rewriting every reference and removing the old record", () => {
    const project = sampleProject();
    const withNodeAsset = commands.updateDialogueStyle(project, { boxAssetId: "a1" });
    withNodeAsset.scenes![0].graph!.nodes!.push({
      id: "n3",
      kind: "setImage",
      x: 0,
      y: 0,
      data: { elementId: "e2", assetId: "a1" },
    });
    const replacement: Asset = {
      id: "a2",
      name: "new-box.png",
      kind: "image",
      path: "assets/images/a2.png",
      mime: "image/png",
      sizeBytes: 20,
    };
    const relinked = commands.relinkAsset(withNodeAsset, "a1", replacement);
    const scene = sceneOf(relinked);
    expect(relinked.assets!.map((asset) => asset.id)).toEqual(["a2"]);
    expect(scene.elements![1].props?.assetId).toBe("a2");
    expect(relinked.dialogueStyle?.boxAssetId).toBe("a2");
    expect(scene.graph!.nodes!.find((node) => node.id === "n3")?.data?.assetId).toBe("a2");

    const wrongKind: Asset = { ...replacement, id: "f1", kind: "font", path: "assets/fonts/f1.ttf", mime: "font/ttf" };
    expect(() => commands.relinkAsset(project, "a1", wrongKind)).toThrow(CommandError);
  });

  it("adds and renames scenes and projects", () => {
    const project = sampleProject();
    const withScene = commands.addScene(project, "s2", "enter-2");
    expect(withScene.scenes).toHaveLength(2);
    expect(withScene.scenes![1]).toMatchObject({ id: "s2", name: "Scene 2" });
    expect(withScene.scenes![1].graph!.nodes![0]).toMatchObject({ id: "enter-2", kind: "enter" });
    expect(commands.renameScene(withScene, "s2", "  Station  ").scenes![1].name).toBe("Station");
    expect(() => commands.renameScene(withScene, "s2", "  ")).toThrow(CommandError);
    expect(commands.renameProject(withScene, "  New Name ").name).toBe("New Name");
    expect(() => commands.renameProject(withScene, "")).toThrow(CommandError);
  });

  it("compares JSON structurally and clones safely", () => {
    expect(jsonEqual({ a: 1, b: [true, null] }, { b: [true, null], a: 1 })).toBe(true);
    expect(jsonEqual({ a: 1, b: undefined }, { a: 1 })).toBe(true);
    expect(jsonEqual({ a: 1 }, { a: "1" })).toBe(false);
    const source = sampleProject();
    const copy = cloneJson(source);
    copy.name = "Changed";
    expect(source.name).toBe("Story");
  });
});
