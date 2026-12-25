# Delivery gates

Retain completed gates. Record evidence in AI_EXPERIMENT. Finish the current build and tests before entering the next phase.

## 1. Foundation

- [x] Verify Wails v3 and TypeScript interface generation using TECH_STACK. Record exact versions and reproducible commands.
- [x] Launch a dark desktop shell. Generate bindings. Show a real native response and a recoverable error.
- [x] Define v1 DTOs and structural validation. Create, save and reopen a minimal draft through Go. Load the reference fixture.
- [x] Gate: clean build, native launch, Go round trip, frontend typecheck and first unit tests pass.

Phase 1 evidence is recorded in AI_EXPERIMENT.md (2026-12-25 entry).

## 2. Projects and layout

Phase 2 evidence is recorded in AI_EXPERIMENT.md (2026-12-25 entry) and docs/evidence/phase2/.

- [x] Read DESIGN.md. Apply the original logo, warm light and dark themes and Studio workspace. Verify both themes at the documented sizes.
- [x] Prepare the versioned schema and compatibility tests in DOMAIN_MODEL. Support project-owned dialogue skins and TTF fonts.

- [x] Implement scoped storage, on-disk conflict checks, import and export, asset validation and missing-file handling.
- [x] Implement canvas transformations, four element kinds, properties, layer operations and command history foundations.
- [x] Gate: create a real project, import an image, edit all four kinds, close and reopen. Verify geometry and references. Run storage and editor tests plus production build.

## 3. Visual programming

- [ ] Reproduce Graph Studio navigation, palette, inspector, minimap, creation from wires and history in both graph scopes.
- [ ] Test typed variables, per-option guards, Modify, Branch and live path inspection with the affinity scenario.

- [ ] Build story visits, endings, branches, named ports and graph diagnostics.
- [ ] Build local graphs, typed variables, dialogue editing, choices, click targets and nonmedia actions.
- [ ] Implement the pure interpreter, preview, trace and restart. Detect stale inputs and immediate loops.
- [ ] Gate: reproduce both example routes in the actual preview, test direct entry and click interaction, save and reopen graphs. Build and run Go, Vitest and browser tests.

## 4. Multimedia

- [ ] Implement dialogue entrance presets, duration, replay, cancellation and reduced motion. Verify imported appearance after reopening.

- [ ] Add audio ownership, fades and duplicate prevention. Implement panel and fullscreen video with completion and failure handling.
- [ ] Gate: complete native playback matrix, resource cleanup and stale callback tests. Repeat the production build and earlier suites.

## 5. Reliability and delivery

- [ ] Complete history coverage, dirty checkpoints, autosave recovery, close safeguards and migrations policy.
- [ ] Complete integrity checks, accessibility pass, clean install rehearsal and user guide with verified commands.
- [ ] Gate: run TEST_PLAN and AUDIT against a production build. Record artifact location, test results, unsupported cases and unresolved defects.
