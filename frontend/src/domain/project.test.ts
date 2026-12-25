import { describe, expect, it } from "vitest";

import type { Project } from "../../bindings/scenekit/internal/project";
import {
  countDiagnostics,
  formatInitial,
  listVariables,
  shortRevision,
  summarizeScenes,
  summarizeStory,
  validateProjectName,
  validateResolutionInput,
} from "./project";

// This is intentionally a plain object literal: generated DTOs are interfaces,
// so the frontend passes plain data without constructors or factories.
const sampleProject = {
  schemaVersion: 1,
  id: "door",
  name: "Locked Door",
  resolution: { width: 1920, height: 1080 },
  assets: [],
  variables: [{ id: "key", name: "hasKey", type: "boolean", initial: false }],
  scenes: [
    {
      id: "hall",
      name: "Hall",
      variables: [{ id: "local", name: "visits", type: "number", initial: 0 }],
      elements: [
        {
          id: "title",
          kind: "text",
          name: "Title",
          x: 0,
          y: 0,
          width: 200,
          height: 40,
          visible: true,
          locked: false,
          opacity: 1,
          props: { text: "Hall", fontSize: 24, color: "#FFFFFF" },
        },
      ],
      exits: [{ id: "openPort", label: "Open" }],
      graph: {
        nodes: [
          { id: "begin", kind: "enter", x: 0, y: 0, data: {} },
          { id: "end", kind: "exit", x: 100, y: 0, data: { exitId: "openPort" } },
        ],
        edges: [{ id: "begin_next", from: "begin", port: "next", to: "end" }],
      },
    },
  ],
  story: {
    startId: "hallVisit",
    nodes: [
      { id: "hallVisit", kind: "visit", x: 0, y: 0, data: { sceneId: "hall" } },
      { id: "free", kind: "ending", x: 100, y: 0, data: { title: "Freedom" } },
    ],
    edges: [{ id: "hallVisit_openPort", from: "hallVisit", port: "openPort", to: "free" }],
  },
} satisfies Project;

describe("project domain helpers", () => {
  it("accepts a plain object as the generated Project interface", () => {
    expect(sampleProject.name).toBe("Locked Door");
    expect(summarizeScenes(sampleProject)).toEqual([
      {
        id: "hall",
        name: "Hall",
        elementCount: 1,
        nodeCount: 2,
        exits: [{ id: "openPort", label: "Open" }],
      },
    ]);
  });

  it("handles null collections from interface-mode DTOs", () => {
    const sparse: Project = {
      ...sampleProject,
      scenes: [
        {
          ...sampleProject.scenes[0],
          variables: null,
          elements: null,
          exits: null,
          graph: { nodes: null, edges: null },
        },
      ],
      story: { startId: "", nodes: null, edges: null },
    };
    expect(summarizeScenes(sparse)[0]).toMatchObject({ elementCount: 0, nodeCount: 0, exits: [] });
    expect(listVariables(sparse).map((row) => row.name)).toEqual(["hasKey"]);
    expect(summarizeStory(sparse)).toEqual({ startLabel: "No start visit", visitCount: 0, endings: [] });
  });

  it("lists story and scene variables with readable initial values", () => {
    expect(listVariables(sampleProject)).toEqual([
      { id: "key", name: "hasKey", type: "boolean", initial: "false", scope: "Story" },
      { id: "local", name: "visits", type: "number", initial: "0", scope: "Hall" },
    ]);
    expect(formatInitial("hello")).toBe('"hello"');
    expect(formatInitial(false)).toBe("false");
    expect(formatInitial({ nested: true })).toBe("—");
  });

  it("summarizes story visits and endings", () => {
    expect(summarizeStory(sampleProject)).toEqual({
      startLabel: "Hall",
      visitCount: 1,
      endings: ["Freedom"],
    });
  });

  it("validates project names", () => {
    expect(validateProjectName("Locked Door")).toBeNull();
    expect(validateProjectName("   ")).toBe("Project name is required.");
    expect(validateProjectName("x".repeat(121))).toBe("Project name must be at most 120 characters.");
  });

  it("validates canvas dimensions", () => {
    expect(validateResolutionInput(1920, 1080)).toBeNull();
    expect(validateResolutionInput(0, 1080)).toContain("Width");
    expect(validateResolutionInput(1920.5, 1080)).toContain("Width");
    expect(validateResolutionInput(1920, 20000)).toContain("Height");
  });

  it("counts diagnostics and shortens revisions", () => {
    expect(
      countDiagnostics([
        { severity: "error", code: "a", message: "A" },
        { severity: "warning", code: "b", message: "B" },
        { severity: "warning", code: "c", message: "C" },
        { severity: "info", code: "d", message: "D" },
      ]),
    ).toEqual({ errors: 1, warnings: 2 });
    expect(shortRevision("sha256:1234567890abcdef1234")).toBe("sha256:1234567890ab…");
    expect(shortRevision("short")).toBe("short");
  });
});
