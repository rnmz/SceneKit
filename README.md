<div align="center">
  <img src="docs/design/SceneKit.png" width="104" alt="SceneKit branching S logo">
  <h1>SceneKit</h1>
  <p><strong>A desktop studio for visual novels.</strong></p>
  <p>Compose a scene, style the dialogue, and keep the story on your own machine.</p>
  <p>
    <a href="#quick-start">Quick start</a> &nbsp;·&nbsp;
    <a href="#your-first-scene">Your first scene</a> &nbsp;·&nbsp;
    <a href="#roadmap">Roadmap</a> &nbsp;·&nbsp;
    <a href="#development">Development</a> &nbsp;·&nbsp;
    <a href="#documentation">Documentation</a>
  </p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/evidence/phase2/scene-1920x1080-dark.png">
    <img src="docs/evidence/phase2/scene-1920x1080-light.png" width="100%" alt="SceneKit Studio with scene thumbnails and layers on the left, a central artboard, and a contextual inspector on the right">
  </picture>
  <br>
  <sub>Studio on Windows 11 &nbsp;·&nbsp; <a href="docs/evidence/phase2/scene-1920x1080-light.png">Light</a> &nbsp;·&nbsp; <a href="docs/evidence/phase2/scene-1920x1080-dark.png">Dark</a></sub>
</div>

## What you can build today

SceneKit works offline. Your story lives in a project folder with a readable `project.json` file and local assets. The editor uses no accounts, hosted services or telemetry. Its interface is in English.

**Studio is ready for scene layout.** You can arrange a background, position a character, and give the dialogue box its own artwork and typography. The desktop app does not yet play branching stories.

| In Studio | What you can do |
| --- | --- |
| **Scenes & layers** | Switch between scenes, arrange text, images, buttons and panels on a fitted 16:9 artboard, and undo or redo edits. |
| **Dialogue** | Position the first dialogue box, apply a custom image skin, import a TrueType font and adjust entrance settings. |
| **Assets** | Import local files, inspect diagnostics and relink missing resources. |
| **Project files** | Open v1 and v2 projects, exchange JSON with asset dependencies and keep a conflict copy when the file changes on disk. |

## Quick start

The verified development target is **Windows 11 x64**. Start with Go, the Wails v3 CLI, Node.js, npm and the WebView2 Runtime installed. The first dependency install may require internet access.

From the repository root in PowerShell, run these commands to build and open the desktop app.

```powershell
npm --prefix frontend ci
wails3 generate bindings -clean=true -ts -i
wails3 build
.\bin\scenekit.exe
```

For live development, run `wails3 task dev` after installing the dependencies and generating bindings. This starts the desktop window and Vite on `127.0.0.1:9245`.

<details>
<summary>Verified Windows toolchain</summary>

These versions were used for the Phase 2 checks on December 25, 2026.

| Tool | Version |
| --- | --- |
| Go | 1.27.4 |
| Wails CLI | 3.2.0 (`wails3`) |
| Node.js | 26.13.0 |
| npm | 12.2.3 |
| WebView2 Runtime | 159.0.4402.78 |
| GCC (MSYS2) | 16.1.0 |

The Windows production build uses `CGO_ENABLED=0`. Other platforms have not been verified.

</details>

## Your first scene

1. **Create a project** in an empty folder. Give the first scene a name such as *Platform 04*.
2. **Set the stage.** Import a background image, add an Image element and position it behind the other layers.
3. **Write a line.** Select the first dialogue and try *“If we miss this train, we’ll have to stay until morning.”*
4. **Give the scene its own look.** Choose a box image and a TTF font. Adjust the placement and entrance duration in the inspector.
5. **Save and reopen** the project to check the layout and asset references.

> [!IMPORTANT]
> Save manually before closing. Autosave recovery is still planned. When moving a project, take the asset folders with it. A JSON export alone does not contain the media files.

### Explore a branching example

[Locked Door](examples/LockedDoor/project.json) is a small v1 story with two routes. Take the key to reach **Freedom**, or leave it to reach **Outside**. Open a copy if you want to edit it. Saving an edited v1 project migrates it to v2.

To check both routes without the desktop player, run the standalone Python fixture checker.

```powershell
python tools/check_example.py
```

The [expected paths](examples/LockedDoor/EXPECTED.md) list each node visited and the final value of `hasKey`. This check covers the example only.

## Roadmap

| Phase | Status | Scope |
| --- | --- | --- |
| 01 · Foundation | Complete | Native shell, Go project model and typed Wails bridge |
| 02 · Studio | Complete | Scene layout, dialogue styling, asset management and file exchange |
| 03 · Visual programming | Next | Scene Graph, Story Graph, variable editing, conditional choices and Play |
| 04 · Multimedia | Planned | Audio, video and playback timing |
| 05 · Reliability | Planned | Autosave recovery, backups and release checks |

**Try the graph design now.** Open [SceneKit-Graph.html](docs/design/SceneKit-Graph.html) locally in a browser. Pan the canvas, connect nodes and run the sample choices. This standalone prototype saves its own graph format. Use it separately from desktop projects.

Studio currently edits the first dialogue node. GIF import is supported, SVG import is deferred, and imported audio and video can be validated but cannot yet be played in Studio.

See the [delivery gates](docs/ROADMAP.md) and [current project state](docs/PROJECT_STATE.md) for implementation details.

## Development

**Go** owns project validation, migration, file access and asset handling. **Wails v3** connects the native services to **Vue 3**, **TypeScript** and **Pinia** through generated interfaces.

| Location | Responsibility |
| --- | --- |
| [main.go](main.go) | Desktop entry point and embedded frontend |
| [internal/project](internal/project/) | Project types, parsing, migrations and validation |
| [internal/storage](internal/storage/) · [internal/assets](internal/assets/) | Atomic writes, conflict handling and scoped media access |
| [internal/application](internal/application/) · [internal/desktop](internal/desktop/) | Workspace operations and native dialogs |
| [frontend/src/editor](frontend/src/editor/) · [frontend/src/stores](frontend/src/stores/) | Studio components, workspace state and undo history |

### Checks

Run from the repository root after the initial setup. Build the frontend before Go checks because `main.go` embeds `frontend/dist`.

```powershell
npm --prefix frontend run typecheck
npm --prefix frontend run lint
npm --prefix frontend test
npm --prefix frontend run build

gofmt -l .
go vet ./...
go test ./...
```

The Phase 2 verification recorded 62 passing frontend tests across seven files, successful Go checks and a native Windows build. See the [verification log](docs/AI_EXPERIMENT.md) and [screenshots](docs/evidence/phase2/). The Playwright script is present, but browser end-to-end coverage is pending.

<details>
<summary>Working with generated bindings</summary>

After changing a bound Go declaration, regenerate the TypeScript interfaces.

```powershell
wails3 generate bindings -clean=true -ts -i
npm --prefix frontend run typecheck
```

Pass typed plain objects to the bridge. Keep generated files under `frontend/bindings/` untouched. The Phase 2 generation reported one service, ten methods and 33 models.

During dependency installation, [go-boundary.js](frontend/scripts/go-boundary.js) writes a module boundary inside `frontend/node_modules/` so root Go commands skip JavaScript dependencies.

</details>

## Documentation

| Topic | Read next |
| --- | --- |
| Product & design | [Product](docs/PRODUCT_SPEC.md) · [Design](docs/DESIGN.md) · [Editor](docs/EDITOR_SPEC.md) · [Target workflow](docs/USER_GUIDE.md) |
| Story logic | [Graphs](docs/GRAPH_SPEC.md) · [Node catalog](docs/NODE_CATALOG.md) · [Runtime](docs/RUNTIME.md) |
| Engineering | [Architecture](docs/ARCHITECTURE.md) · [Stack](docs/TECH_STACK.md) · [Data model](docs/DOMAIN_MODEL.md) · [API](docs/API_CONTRACT.md) |
| Local resources | [Storage](docs/FILE_STORAGE.md) · [Security](docs/SECURITY.md) · [Media](docs/MEDIA.md) |
| Quality & decisions | [Test plan](docs/TEST_PLAN.md) · [Audit](docs/AUDIT.md) · [Decisions](docs/DECISIONS.md) |
| Coding agents | [Working protocol](AGENTS.md) · [Project rules](RULES.md) |
