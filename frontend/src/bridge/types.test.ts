import { describe, expect, it } from "vitest";

import type { ErrorInfo } from "../../bindings/scenekit/internal/application";
import {
  BridgeError,
  bridgeErrorFromInfo,
  normalizeBridgeFailure,
  unwrapEnvelope,
} from "./types";

const errorInfo: ErrorInfo = {
  code: "INVALID_PROJECT",
  message: "Project file is invalid: name: is required",
  fieldPath: "name",
  entityId: "door",
  retryable: false,
};

describe("bridge error normalization", () => {
  it("turns an error envelope into a BridgeError with all fields", () => {
    try {
      unwrapEnvelope({ error: errorInfo, session: undefined });
      throw new Error("expected unwrapEnvelope to throw");
    } catch (error) {
      expect(error).toBeInstanceOf(BridgeError);
      const bridgeError = error as BridgeError;
      expect(bridgeError.code).toBe("INVALID_PROJECT");
      expect(bridgeError.message).toBe(errorInfo.message);
      expect(bridgeError.fieldPath).toBe("name");
      expect(bridgeError.entityId).toBe("door");
      expect(bridgeError.retryable).toBe(false);
    }
  });

  it("returns successful envelopes unchanged", () => {
    const response = { session: { workspaceId: "ws", revision: "rev" }, error: null };
    expect(unwrapEnvelope(response)).toBe(response);
    expect(unwrapEnvelope({ error: null })).toEqual({ error: null });
  });

  it("preserves cancellation as a normal coded outcome", () => {
    const cancelled = bridgeErrorFromInfo({ code: "CANCELLED", message: "Cancelled.", retryable: false });
    expect(cancelled.code).toBe("CANCELLED");
    expect(cancelled.retryable).toBe(false);
  });

  it("normalizes unknown transport failures without leaking details", () => {
    const existing = new BridgeError(errorInfo);
    expect(normalizeBridgeFailure(existing)).toBe(existing);

    const failure = normalizeBridgeFailure(new Error("internal stack trace details"));
    expect(failure.code).toBe("IO_ERROR");
    expect(failure.retryable).toBe(true);
    expect(failure.message).toBe("The desktop bridge request failed.");
    expect(failure.message).not.toContain("stack");
  });
});
