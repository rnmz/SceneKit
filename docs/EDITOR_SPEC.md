# Desktop editor specification

## Workspace

Follow DESIGN.md with warm light and dark themes. Define CSS tokens for surfaces, borders, text, accent, focus, danger and spacing. Use a compact toolbar with project name, dirty indicator, save, undo, redo and play. Show three labeled workspaces: Scene, Scene Graph and Story Graph. Keep selected scene and visit context visible. Start with a useful Create or Open action on an empty workspace.

Use a resizable left rail for scenes, layers, variables and assets. Place the selected workspace in the center and a contextual inspector on the right. Put diagnostics in a collapsible bottom drawer. At narrow widths collapse side panels into accessible drawers. Check 1280 by 720 and 1920 by 1080 with display scaling. Avoid horizontal overflow of primary controls.

## Canvas

Use one logical coordinate system for editing and playback. Fit the canvas preserving aspect ratio, letterbox unused space and invert pan and zoom for pointer positions. Dragging 100 screen pixels at 50 percent zoom moves 200 logical pixels. Keep selection handles constant in screen size. Capture the pointer during transforms and cancel on Escape or lost capture. Commit once on release.

Support creation, selection, movement, resizing, duplication, deletion, layer reordering, hide and lock. Expose numeric X, Y, width, height and opacity. Show kind-specific fields from DOMAIN_MODEL. Prevent invalid dimensions. Keep partially offscreen content selectable in Layers. Use shared rendering components in edit and preview modes. Render narrative overlays above scene content with readable contrast and visible focus.

## Inspector and input

Validate locally on edit and commit on Enter or blur. Escape restores the previous value. Never steal Delete, Space or undo from focused text fields. Support Ctrl+S, Ctrl+Z, Ctrl+Shift+Z and Ctrl+D on Windows. Include keyboard equivalents for pointer-only actions. Confirm destructive changes with dependency counts.

Dialogue Block opens a large ordered line editor. Add, reorder, duplicate and delete rows. Show speaker and text inline, line count on collapsed nodes and an excerpt of the first line. Preserve line IDs on reorder. Choice inspector exposes prompt, option order, visibility policy and condition rows. Use typed value controls and readable variable names.

## History

Use reversible document commands or bounded immutable snapshots. Keep a saved-content checkpoint independent of the undo cursor. Clear redo on new edits. Undo to saved content clears dirty state. Failed commands leave data and history unchanged. Exclude camera moves, selections and playback. Warn before closing or switching a dirty document with Save, Discard and Cancel. Failed save keeps the document open.

## Approved appearance controls

Follow [DESIGN](DESIGN.md) and its Studio reference. Offer a project image for the dialogue box, a project TTF font, restore-default actions, and None, Fade, Rise, Slide and Pop with replay and a 100–1600 ms duration. Use an optional project dialogueStyle record with boxAssetId, fontAssetId, entrance and durationMs. Omitted assets use built-in defaults. Persist through save and reopen. Keep changes undoable. Respect reduced motion. Do not animate the editor chrome.
