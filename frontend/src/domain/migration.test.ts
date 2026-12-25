import { describe, expect, it } from "vitest";

import type { Asset, Project } from "../../bindings/scenekit/internal/project";
import * as commands from "./commands";
import { CommandError } from "./commands";
import { MAX_SAFE_INTEGER, MIN_SAFE_INTEGER, migrateToV2, MigrationError } from "./migration";

function v1Project(): Project {
  return {
    schemaVersion: 1,
    id: "legacy",
    name: "Legacy",
    resolution: { width: 1920, height: 1080 },
    assets: [],
    variables: [
      { id: "flag", name: "flag", type: "boolean", initial: false },
      { id: "count", name: "count", type: "number", initial: 3 },
      { id: "label", name: "label", type: "string", initial: "hello" },
    ],
    scenes: [
      {
        id: "s1",
        name: "Scene 1",
        variables: [{ id: "local", name: "local", type: "boolean", initial: true }],
        elements: [],
        exits: [],
        graph: { nodes: [{ id: "enter", kind: "enter", x: 0, y: 0, data: {} }], edges: [] },
      },
    ],
    story: {
      startId: "visit",
      nodes: [{ id: "visit", kind: "visit", x: 0, y: 0, data: { sceneId: "s1" } }],
      edges: [],
    },
  };
}

describe("v1 to v2 migration", () => {
  it("maps legacy variables without mutating the source", () => {
    const source = v1Project();
    const before = JSON.stringify(source);
    const migrated = migrateToV2(source);

    expect(JSON.stringify(source)).toBe(before);
    expect(migrated.schemaVersion).toBe(2);
    expect(migrated.dialogueStyle).toBeUndefined();
    expect(migrated.variables).toEqual([
      { id: "flag", name: "flag", type: "bool", initial: false },
      { id: "count", name: "count", type: "integer", min: MIN_SAFE_INTEGER, max: MAX_SAFE_INTEGER, initial: 3 },
      { id: "label", name: "label", type: "string", initial: "hello" },
    ]);
    expect(migrated.scenes?.[0].variables?.[0]).toEqual({ id: "local", name: "local", type: "bool", initial: true });
    expect(migrateToV2(migrated)).toBe(migrated);
  });

  it("rejects fractional numbers without rounding", () => {
    const source = v1Project();
    source.variables = [{ id: "ratio", name: "ratio", type: "number", initial: 1.5 }];
    const before = JSON.stringify(source);
    expect(() => migrateToV2(source)).toThrow(MigrationError);
    expect(() => migrateToV2(source)).toThrow(/fractional initial value 1\.5/);
    expect(JSON.stringify(source)).toBe(before);
  });

  it("upgrades a v1 project when writing v2 dialogue or font fields", () => {
    const source = v1Project();
    const styled = commands.updateDialogueStyle(source, { entrance: "fade", durationMs: 600 });
    expect(styled.schemaVersion).toBe(2);
    expect(styled.dialogueStyle).toMatchObject({ entrance: "fade", durationMs: 600 });
    expect(styled.variables?.[0].type).toBe("bool");
    expect(source.schemaVersion).toBe(1);

    const font: Asset = {
      id: "font1",
      name: "story.ttf",
      kind: "font",
      path: "assets/fonts/font1.ttf",
      mime: "font/ttf",
      sizeBytes: 20,
    };
    const withFont = commands.addAsset(source, font);
    expect(withFont.schemaVersion).toBe(2);
    expect(withFont.assets?.map((asset) => asset.id)).toEqual(["font1"]);
  });

  it("blocks v2 writes on a fractional v1 project without mutation", () => {
    const source = v1Project();
    source.variables = [{ id: "ratio", name: "ratio", type: "number", initial: 1.5 }];
    const before = JSON.stringify(source);
    expect(() => commands.updateDialogueStyle(source, { entrance: "fade" })).toThrow(CommandError);
    expect(JSON.stringify(source)).toBe(before);
  });
});
