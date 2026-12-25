import type { Project, Variable } from "../../bindings/scenekit/internal/project";

export const MIN_SAFE_INTEGER = -9007199254740991;
export const MAX_SAFE_INTEGER = 9007199254740991;

export class MigrationError extends Error {
  readonly fieldPath?: string;

  constructor(message: string, fieldPath?: string) {
    super(message);
    this.name = "MigrationError";
    this.fieldPath = fieldPath;
  }
}

/**
 * Upgrades a v1 project copy to the v2 contract. Legacy boolean variables become
 * bool and integral number variables become bounded integers. Fractional
 * numbers are rejected instead of being rounded.
 */
export function migrateToV2(project: Project): Project {
  if (project.schemaVersion === 2) {
    return project;
  }
  if (project.schemaVersion !== 1) {
    throw new MigrationError(`Unsupported schema version ${project.schemaVersion}; only version 1 can be migrated to version 2.`, "schemaVersion");
  }
  const copy = JSON.parse(JSON.stringify(project)) as Project;
  copy.schemaVersion = 2;
  delete copy.dialogueStyle;
  migrateVariables(copy.variables, "variables");
  for (const [sceneIndex, scene] of (copy.scenes ?? []).entries()) {
    migrateVariables(scene.variables, `scenes[${sceneIndex}].variables`);
  }
  return copy;
}

function migrateVariables(variables: Variable[] | null | undefined, path: string): void {
  for (const [index, variable] of (variables ?? []).entries()) {
    const variablePath = `${path}[${index}]`;
    switch (variable.type) {
      case "boolean":
        if (typeof variable.initial !== "boolean") {
          throw new MigrationError(`Variable "${variable.name}" does not have a boolean initial value.`, `${variablePath}.initial`);
        }
        variable.type = "bool";
        delete variable.min;
        delete variable.max;
        break;
      case "string":
        if (typeof variable.initial !== "string") {
          throw new MigrationError(`Variable "${variable.name}" does not have a string initial value.`, `${variablePath}.initial`);
        }
        delete variable.min;
        delete variable.max;
        break;
      case "number": {
        if (typeof variable.initial !== "number" || !Number.isFinite(variable.initial)) {
          throw new MigrationError(`Variable "${variable.name}" does not have a finite numeric initial value.`, `${variablePath}.initial`);
        }
        if (!Number.isInteger(variable.initial)) {
          throw new MigrationError(
            `Variable "${variable.name}" has fractional initial value ${variable.initial} and cannot be converted to an integer without rounding.`,
            `${variablePath}.initial`,
          );
        }
        if (!Number.isSafeInteger(variable.initial)) {
          throw new MigrationError(`Variable "${variable.name}" is outside the safe integer range.`, `${variablePath}.initial`);
        }
        variable.type = "integer";
        variable.min = MIN_SAFE_INTEGER;
        variable.max = MAX_SAFE_INTEGER;
        break;
      }
      default:
        throw new MigrationError(`Unsupported variable type "${variable.type}".`, `${variablePath}.type`);
    }
  }
}
