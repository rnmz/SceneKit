# Product specification

A writer creates a playable branching story without code. A scene is a reusable visual layout with an internal script graph. A story graph arranges visits to those scenes. A single classroom conversation with many lines, choices and reactions can occupy one scene.

## Required journey

1. Create a named project in a chosen directory. Choose a canvas resolution, default 1920 by 1080. Start with one editable scene, one story visit and a designated start.
2. Import local media. Place Text, Image, Button and Panel elements. Configure layers and properties. Save and reopen without losing layout.
3. Create story variables and scene-local variables. Write dialogue blocks, bind a button to an action and create a conditional choice.
4. Connect named scene exits to visits or endings. Inspect unreachable content and repair missing connections.
5. Play from start or a selected visit. Observe active nodes and values. Restart without changing the saved project.
6. Add music, sound and video. Confirm cleanup on transition, restart and close. Undo edits, recover a newer autosave and exchange project JSON.

## Scope boundary

MVP includes the roadmap gates and all entries marked required in NODE_CATALOG. Later candidates include Character Studio, animated poses, particles, camera tools, asynchronous parallel branches, reusable functions, persistent unlocks, voice tooling, custom plugins, cloud collaboration, web publishing and standalone game export. Keep the initial UI free of placeholders for future systems.

## Approved editor revision

DESIGN.md and GRAPH_SPEC define the approved workspaces. Include bounded integer, string and bool variables, conditional options, editable node connections, an infinite canvas, custom dialogue box images, imported TTF fonts and the five specified entrance settings. These scoped effects are part of delivery. General animation authoring remains deferred.
