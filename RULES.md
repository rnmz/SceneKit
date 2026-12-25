# SceneKit project rules

## Approved design

docs/DESIGN.md governs visual decisions. Preserve the supplied logo, light and dark themes, unrestricted graph navigation and editable branching. Deliver accessible working controls and verify against the references. Keep demo code, assets other than the approved logo, and demo storage outside the production bundle. The existing native persistence and validation boundary remains authoritative.

## Product

- Use SceneKit consistently in the application, examples, identifiers where appropriate and documentation. Do not introduce a dependency on Apple's SceneKit framework.
- English only for product UI, errors, comments, documentation, examples, identifiers and tests. No locale selector, translation catalog or localization framework. Preserve Unicode in user files and authored text.
- The complete workflow runs locally without accounts, network services or telemetry. No arbitrary scripts, embedded web pages or executable story expressions.
- Prioritize readable stories, reversible editing and reliable playback. Defer general game engine features. Never expand a phase to accommodate speculative extension points.

## Architecture

- Go owns project validity, format versions, migrations and disk access. Use the standard library first. All paths supplied across the bridge are untrusted.
- Vue components present state and translate gestures into typed commands. Pinia coordinates editor state. One pure TypeScript runtime drives every playback surface.
- Generate Wails v3 TypeScript DTOs as interfaces. Pass plain objects without DTO constructors, static factories or instanceof checks. Keep business logic in separate functions and modules. This rule applies to bridge DTOs only.
- Use Wails-generated bindings and a narrow typed adapter. No custom RPC, duplicate transport, web server for project editing or handwritten copies of generated clients.
- Keep Vue Flow types inside the graph adapter. Persist stable domain identifiers and coordinates. Never serialize component instances, browser handles or object URLs.
- Make dependencies explicit. Prefer small named functions and plain data. Avoid global mutable services, reflection-based registries and abstractions without a current caller.

## Quality and safety

- No silent overwrites, automatic downgrade, destructive migration, arbitrary file reads, external asset URLs or executable imports. Preserve recovery data after failure.
- Return actionable errors. Do not ignore Go errors, suppress type failures, weaken assertions, disable validation or hide build warnings to pass a gate.
- No production mock data, dummy commands or fake success states. Test doubles belong behind test adapters.
- Review new dependencies for need, maintenance, licensing and packaging impact. Commit lockfiles. Exclude local projects, build output, caches and secrets.
- Keep one canonical copy of each specification. Update docs, tests and example data when the contract changes.
