# SceneKit design contract

Status — approved by the owner for production implementation. All interface copy is English. Use this file when planning, implementing and reviewing editor changes.

## Reference hierarchy

1. [Graph Studio](design/SceneKit-Graph.html) is the primary reference for both graph workspaces. Open it locally. Try connecting nodes, panning beyond the sample, changing a variable and playing both routes.
2. [Studio](design/SceneKit-Studio.html) defines the scene canvas, layers, dialogue inspector, appearance controls and choice feedback. Its bounded graph sketches are superseded by Graph Studio.
3. [Original app icon](design/SceneKit.png) is the supplied artwork. Preserve the coral branching S, hollow endpoints, cream background, aspect ratio and clear space. Use the same image in both themes. Label the app SceneKit. Never draw a substitute lettermark.
4. The contracts in GRAPH_SPEC, DOMAIN_MODEL, NODE_CATALOG and RUNTIME govern production semantics. Prototype data, fixed demo IDs, localStorage keys, inline event handlers and simplified JSON belong to the examples only. Run the references outside the privileged WebView. Never ship them as application screens.

## Visual system

Use shared CSS custom properties with these values. The first launch opens in light mode. Remember an explicit theme change as an application preference across restarts without making the project dirty.

| Token | Light | Dark |
| --- | --- | --- |
| canvas | #FBF8F4 | #171412 |
| surface | #FFFFFF | #25201D |
| text | #302923 | #FFF5EE |
| secondary | #796F67 | #C2B5AB |
| border | #E6DDD3 | #443932 |
| subtle | #F6F2EC | #332C26 |
| accent | #BD5336 | #F29274 |
| selected surface | #FCECE5 | #492E24 |

Primary buttons use white on #BD5336, hover #A94329. Retain the warm paper canvas and sparse dot grid. Keep decorative shadows subtle. Use Segoe UI with system sans-serif fallbacks, 13px body, 12px secondary, 11px uppercase section headings with 1.35px tracking, 14px semibold node headings, 20px semibold wordmark. Use a monospace face for expressions and values. Imported story fonts affect story content only. Target 8px control corners, 12px floating panels and 14px cards. Use consistent vector equivalents for prototype glyphs with accessible names and tooltips.

## Graph workspace

At 1440 × 900 use a 62px header, 30px status bar, 276px scrollable inspector and a canvas occupying the remaining client area. Header order is brand, project and scene breadcrumb, workspace, undo/redo, export/import, theme, Play. Keep a direct path back to Scene and Story Graph. Show node and connection counts, shortcut hints and accurate save status. Treat exports as explicit file operations through the native project service. Never imply that the prototype graph JSON is a project file.

Anchor the vertical creation palette 17px from the left and 18px from the top. Anchor zoom, percentage, Fit and help at bottom left and a 160 × 104 minimap at bottom right. Controls remain screen-sized as the graph moves. At widths below 1050px shorten breadcrumbs and hints, use a 235px inspector and a 118 × 76 map. Collapse to an inspector drawer before controls overlap. Preserve keyboard access and visible focus.

Cards are 222 logical pixels wide with content-driven height. Show a 27px icon tile, title and short display identifier. Use scene previews for visits, speaker portraits or initials for dialogue, one row per option for choices, expression chips for Modify and Branch, and distinct finish markers. Show missing art gracefully. Use actual assets, variables and labels. Do not copy the station illustration into new projects.

| Role | Icon ink | Tile | Content |
| --- | --- | --- | --- |
| Start / Enter | #296D55 | #DCF2E7 | Entry marker and scene context |
| Dialogue | #62539B | #EEE7FF | Speaker and excerpt |
| Choice | #A54C34 | #FFE7DB | Prompt and guarded option rows |
| Modify | #976010 | #FFEDC8 | Typed operation and amount |
| Branch | #276D88 | #DDF1F8 | Expression, True and False |
| Exit / Ending | #A34363 | #FCE4EC | Destination or ending title |

Use round 16px ports and a larger invisible hit area. Align inputs left and outputs right at each row center. Use cubic curves, 3px default stroke #B79E90, True #66A390, False #DA886B and a 5px selected accent stroke. Give wires a generous invisible selection path. Pair color with text. Recompute anchors after edits, wrapping, zoom and font loading. Selected cards have a 2px accent outline with 3px offset. Distinguish execution highlighting from edit selection.

## Workspace behavior

Follow GRAPH_SPEC for every camera and connection gesture. Inspecting a node replaces the top inspector section with editable fields. Keep scoped variables and connection diagnostics below. Clicking a diagnostic centers the owning node. Provide empty, invalid, selected, focused, disabled, dragging, connecting, and playing states. Explain rejected links and preserve the previous graph. Only show a positive connection status after checking all required outputs.

For scene editing retain the left scene thumbnails and layers, central fitted artboard and contextual right inspector. Keep dialogue transforms, speaker, text, opacity, image skin, TTF and entrance controls together. Show choice consequences below the canvas for the selected choice. Compute the displayed before/after state from the real interpreter using a labeled preview state. Mark unknown outcomes when a path depends on future player input. Never apply preview effects to the saved story.

## Review evidence

Capture the implemented scene canvas and both graphs in light and dark themes at 1280 × 720 and 1920 × 1080. Inspect at 100% and 150% display scaling. Compare against both reference files using the same viewport and zoom. Verify clipping, wire alignment, legibility, focus, minimap jumps and long names. Record differences and reproduced checks in AI_EXPERIMENT. A screenshot cannot establish interaction correctness. Run the cases in TEST_PLAN before checking a roadmap item.
