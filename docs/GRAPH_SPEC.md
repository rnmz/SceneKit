# Graph editing and integrity

## Story graph

Create a visit by dragging a scene into the story. One definition can have multiple visits with different destinations. Mark one visit Start using a context action and a visible badge. Each exit in the definition creates a port on every visit. Visit output keys equal exit IDs. Connect them to a visit, a story branch or an ending. A story branch reads story variables only. Terminal endings carry an author-defined title.

Double-click a visit to enter the definition. Show a breadcrumb with visit context and usage count. Renaming an exit preserves links. Before deletion show all affected exit nodes and visit edges. Require explicit replacement or confirmed removal of dependent records in one undoable command. Apply equivalent reference checks to scene, variable, option, element and asset deletion.

## Scene graph

Exactly one enter root per playable scene. Click roots bind to distinct button or image IDs. One interactive wait can dispatch among these roots. Graph edges never cross scope. Choice outputs use immutable option IDs. Two branches may converge at any non-root input. Each output accepts at most one edge. Reconnecting an occupied port must visibly replace the prior connection as a single command.

## Editing gestures

Pan with middle drag or Space plus drag. Zoom around the pointer. Fit all with F or the Fit button. Open a searchable node menu on empty-space right click or from a dragged output. Filter by graph scope. Show port names and direction. Reject illegal connections before commit and explain why. Use a labeled start badge, text and icons alongside category colors.

Marquee-select, move groups, duplicate with fresh IDs, remap internal links and preserve valid external resource references. Exclude outgoing edges to nonselected nodes when copying. Prevent duplicate entry roots. Group a complete drag into one undo step. Persist node positions. Jump from diagnostics to the relevant graph, node and field.

## Static analysis

Index entities before resolving edges. Validate port existence, source cardinality, target eligibility, branch coverage, reachable exits and story destinations. Treat click handlers as possible successors of waitForClick. Warn on unreachable islands. Detect reachable cycles that can execute indefinitely without a real suspension, including cycles through visit entry and exit. Reject unconditional immediate loops. Warn on conditional cycles and enforce the runtime budget. A zero-duration timer cannot break a loop.

## Approved canvas behavior

Apply to both graph scopes. Keep independent camera transforms per graph. Allow unrestricted negative and positive coordinates. Never clamp movement to an artboard. Drag blank space, middle-drag or Space-drag anywhere to pan. Shift-drag blank space selects a marquee. Wheel zoom preserves the world point beneath the cursor. Convert pointer coordinates through the inverse viewport transform exactly once. Keep camera changes out of history and project dirty state. Preserve the camera when editing. Fit on first open or explicit F, with padding for floating controls.

Click the minimap to jump. Display the visible rectangle and all node bounds. Add via the palette, searchable context menu or a dropped wire. Support output-to-input drag and sequential clicks. Empty-space drop opens a menu at the world position. Create and connect as one undoable command. Escape cancels without losing a previous edge. Select wires by their widened hit region. Delete removes selection. Ctrl+D duplicates eligible nodes. Ctrl+Z and Ctrl+Shift+Z undo and redo. Suppress canvas shortcuts in forms and dialogs.

Prototype Start represents enter inside a scene. Prototype Ending maps to a named scene exit connected to a story ending. Keep stable option IDs instead of positional port indices. Choice guards determine visibility or availability before selection. Modify on a chosen output changes the variable after selection. Branch evaluates the current state when reached. An inline consequence editor must update the same underlying Modify node to prevent double application. Show active path and current variable values in Play. Restore the editor viewport on close.
