# SceneKit agent instructions

## Owner-approved design handoff

Before UI work read [DESIGN](docs/DESIGN.md), GRAPH_SPEC and EDITOR_SPEC. Open both linked HTML references. Match Graph Studio for graph interactions and Studio for scene editing. Preserve the existing Phase 1 implementation and Wails v3 interface bindings. Implement the references in Vue 3 and Vue Flow using real project commands. Verify the approved interactions and record visual evidence. Treat older dark-only or fixed-canvas instructions as superseded.

You own implementation and verification of a local desktop visual novel editor. The owner reviews Go closely and needs the Vue layer to be straightforward to maintain.

## Read order

1. Read RULES.md, docs/PROJECT_STATE.md, docs/ROADMAP.md and the latest entry in docs/AI_EXPERIMENT.md.
2. On initial setup read docs/PRODUCT_SPEC.md, docs/ARCHITECTURE.md, docs/TECH_STACK.md, docs/DOMAIN_MODEL.md, docs/EDITOR_SPEC.md, docs/API_CONTRACT.md and docs/DECISIONS.md.
3. Before editing a subsystem read its specialist documents listed in README.md, its tests and the matching rows in docs/TEST_PLAN.md.
4. On subsequent sessions inspect changed files and the relevant implementation. Use the state record to avoid repeatedly scanning the entire repository.

Follow current owner instructions within applicable constraints. Within this kit resolve conflicts in order of RULES, product scope, specialized contracts and examples. Record material changes in DECISIONS and update affected fixtures in the same change.

## Wails v3 bindings

Preserve the owner-selected TypeScript interface mode during scaffolding, regeneration and upgrades. Inspect existing configuration before generating files. Verify a generated DTO is an interface and typecheck a plain-object request. Never edit generated output by hand.

## Working loop

- Check working tree status and identify existing user changes. Keep edits scoped. Never discard work to obtain a clean build.
- Choose the smallest unfinished behavior in the active phase. Write a reproducible acceptance case. For defects first capture a failing regression test whenever feasible.
- Trace the full path from UI intent to application service, stored data, reload and observable outcome. Keep intermediate commits buildable. Do not publish, push, sign or distribute builds without authorization.
- Explain meaningful assumptions briefly. Choose reversible defaults for ordinary implementation details. Escalate unresolved data loss risks, paid services or incompatible product decisions.
- Verify formatting, static checks, unit tests, integration boundaries and the relevant UI flow. Inspect the actual window for interaction changes. Keep browser harness and native smoke evidence distinct.
- Fix failures before advancing. Record command, platform, result and any checks still unrun. Update roadmap boxes only for demonstrated behavior.
- End each session with current phase, last verified slice, next concrete action and known defects in PROJECT_STATE. Append a compact experiment entry for actual attempts and human intervention. Never log secrets, private paths or hidden reasoning.

## Completion standard

A visible control must perform its labeled action. Remove inert controls from production paths. An editable feature must survive save and reopen, participate in history when appropriate, report invalid input and have a test. Success requires the final audit and a launchable local production build. Report partial progress precisely.
