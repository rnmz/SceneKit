# Verification matrix

Use deterministic clocks, stable IDs and disposable project directories. Test both successful output and absence of unintended mutation. Keep the original example unchanged.

| ID | Exercise | Expected result |
| --- | --- | --- |
| G01 | Decode, validate, encode and reopen LockedDoor in Go | Same typed values, ports and array ordering |
| G02 | Duplicate an ID, remove a target, change a literal type, use an unknown version separately | Precise diagnostics and original bytes preserved |
| G03 | Save during concurrent edit and external modification | New edit stays dirty, stale disk write rejected |
| G04 | Inject write, flush and replacement failures | Last valid document remains recoverable |
| G05 | Try path escapes, sibling prefix, links and mismatched media | No access outside the selected root |
| E01 | Drag at 50 and 200 percent zoom, undo and redo | Correct logical movement and one history item per gesture |
| E02 | Rename an exit, duplicate a visit, reconnect only one | Independent routes and stable exit IDs after reload |
| E03 | Delete a referenced element, cancel then confirm and undo | No mutation on cancellation, full restoration on undo |
| E04 | Edit a line while pressing Delete and Ctrl+Z | Text input retains focus and graph stays intact |
| R01 | Run both routes in examples/LockedDoor/EXPECTED.md | Matching ending, variable and trace |
| R02 | Test every comparator, all/any, false, zero, empty text and invalid types | Exact typed outcomes without coercion |
| R03 | Double-click a choice and send a stale timer after restart | Only the intended transition occurs |
| R04 | Revisit a definition and preview directly | Locals reset and story values follow documented scope |
| R05 | Execute an immediate loop and a legitimate waiting loop | Guard stops runaway execution, waiting loop remains usable |
| R06 | Arm click, hide a target and click another | Only the visible bound target runs once |
| M01 | Play the same track twice, change visit, restart ten times | Correct lifetime and zero leaked handles |
| M02 | End, skip and fail a video, then deliver a late callback | Exactly one permitted continuation |
| P01 | Recover an autosave and simulate a damaged recovery file | Explicit recovery choice and intact canonical file |
| P02 | Export JSON, import into new folder with and without assets | Safe copies or actionable missing-media diagnostics |

## End-to-end evidence

Use Playwright against the frontend with a typed test bridge for repeatable workflows. Separately run the packaged desktop app with real dialogs, native paths and generated bindings. Record build, host, exact actions and actual outcomes. A browser pass alone cannot close a native gate.

Build a second story manually using all four element kinds. Bind a button to a click root through waitForClick. Add a dialogue block, variable change, conditional choice, two exits, sound and a blocking video. Play both paths, save, reopen, change the route and play again. Check keyboard navigation and scaled display.

## Approved design and graph acceptance

- D01. Complete DESIGN.md visual comparisons, including theme persistence, long content and original logo.
- D02. In both graphs place nodes at negative and positive coordinates beyond 10,000 logical pixels. Pan, zoom around a port, jump by minimap and press F. Camera changes alone leave history and dirty state untouched.
- D03. Connect by drag and by click. Drop on empty space, cancel, then create a node. Undo once. Replace a connection and undo. Reorder options, save and reopen. Verify target IDs.
- D04. Scene 03 starts with affinity 0 in [0,100]. X adds 50 and Y adds 0. A later choice shows Tell Mika the truth only when affinity >= 50. Keep quiet is unconditional. Verify both runs, restart, exact threshold, 80 + 50 = 100 and negative clamping. Repeat with string equality and bool guards.
- D05. Import a skin and TTF, exercise all entrance settings and verify save, reopen, missing media, preview cleanup and fallback.
- D06. Open the v1 fixture, migrate a copy and verify both paths. Reject fractional conversion without mutating the source.
