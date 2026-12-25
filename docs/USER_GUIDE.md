# Authoring walkthrough

## Currently available (Phase 2)

1. Launch SceneKit; the first launch opens in light mode. Toggle the theme in the header; the preference is remembered across restarts without marking the project dirty.
2. Create a project by entering its name and choosing an empty or new folder. SceneKit writes `project.json` (schema version 2) and creates the `assets/` and `.scenekit/` folders.
3. In Studio, select a scene thumbnail or add a scene. Use the Layers section to select Dialogue or an element, add Text, Image, Button or Panel layers, toggle visibility/lock, and drag or resize selections on the fitted artboard. Use the inspector for exact X/Y/width/height/opacity, kind properties, arrange, duplicate and delete.
4. Select Dialogue to edit the first dialogue line's speaker/text, transform, opacity, box image, TTF font, entrance effect and 100–1600 ms duration. Missing media shows a warning and Relink action.
5. Use Undo/Redo, Ctrl+S to save, and the header Close/Import actions. Unsaved changes prompt Save, Discard or Cancel. If the file changed on disk, SceneKit preserves your version under `.scenekit/conflicts/` and offers Reload from disk or Export to a new location.
6. Export writes the validated project JSON and lists asset dependencies; Import copies a project JSON and its existing assets into an empty folder and reports missing files.

The graph and playback walkthrough below is the target workflow for later phases.

1. Create a project called Locked Door. Choose a new folder. Keep the default canvas size.
2. Name the first scene Hall. Create a story bool called hasKey with initial value false.
3. In Scene Graph connect Enter to a Choice asking what to do. Add Take the key and Leave it.
4. On Take the key, set hasKey to true. Connect both routes to a Branch checking hasKey == true.
5. Create exits Open and Locked. Connect the true and false outputs to their respective Exit nodes.
6. In Story Graph mark the Hall visit as Start. Connect Open to the Freedom ending and Locked to the Outside ending.
7. Play both routes from a fresh start. Inspect the active node and the value of hasKey. Save and reopen.
8. To add a clickable object, place a Button in Scene. Insert Wait for Click before the choice and connect a Click root bound to the button to that choice. Make sure the button is visible.

If playback is blocked, open Diagnostics and select the first error. Check required outputs, missing assets and variable types. A saved draft may still need connections before it can play.
