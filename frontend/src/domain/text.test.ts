import { describe, expect, it } from "vitest";

import { decodeText, renderTextPreview, validatePlaceholders } from "./text";

describe("text placeholder parsing", () => {
  it("splits literal text and {name} placeholders", () => {
    expect(decodeText("Hello {hasKey}, {{literal}} {count}!")).toEqual({
      segments: [
        { literal: "Hello " },
        { placeholder: "hasKey" },
        { literal: ", {literal} " },
        { placeholder: "count" },
        { literal: "!" },
      ],
    });
  });

  it("rejects malformed braces", () => {
    for (const bad of ["unclosed {name", "unmatched }", "empty {}", "nested {a{b}}"]) {
      expect(decodeText(bad).error).toBeTruthy();
    }
  });

  it("validates placeholder names against a scope", () => {
    const names = new Set(["hasKey", "route"]);
    expect(validatePlaceholders("Key: {hasKey}", names)).toBeNull();
    expect(validatePlaceholders("Key: {missing}", names)).toContain("{missing}");
    expect(validatePlaceholders("Broken {hasKey", names)).toContain("unclosed");
  });

  it("renders a single pass with escaped braces", () => {
    const values = new Map<string, unknown>([
      ["hasKey", true],
      ["route", "{not-a-placeholder}"],
    ]);
    expect(renderTextPreview("{{raw}} {hasKey} → {route}", values)).toBe("{raw} true → {not-a-placeholder}");
  });
});
