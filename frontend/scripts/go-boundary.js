// Creates a Go module boundary inside node_modules so root Go tooling
// (go vet ./..., go test ./...) does not descend into JavaScript dependencies.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const file = path.join(here, "..", "node_modules", "go.mod");
fs.mkdirSync(path.dirname(file), { recursive: true });
fs.writeFileSync(file, "module scenekit/node_modules\n\ngo 1.26.0\n");
