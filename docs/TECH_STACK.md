# Toolchain and bootstrap

Target Windows desktop first. Preserve portable domain code. Only claim platform support after testing.

1. Inspect OS, architecture, Go, Node, package managers, installed Wails CLIs, native build prerequisites and WebView availability. Capture actual outputs from go version, go env GOOS GOARCH, node --version, npm --version and applicable CLI help or diagnostics.
2. Use Wails v3 with TypeScript interface bindings. Preserve the installer selection. Verify the installed CLI, Go module and generator configuration against the matching official documentation. Confirm the application builds, launches and returns a typed result. Diagnose incompatibilities before proposing any version change.
3. Use an existing lockfile's package manager or npm by default. Choose mutually supported Vue 3, TypeScript strict mode, Vite, Pinia, Vue Flow, Vitest and Playwright releases. Pin the resulting toolchain and retain a reproducible install command.
4. Use DOM and SVG for canvas content, Web Audio for sound and HTML video for playback. Confirm actual media support in the packaged WebView.
5. Document exact verified setup, binding generation, development, tests and packaging commands in README. Provide frontend scripts for typecheck, lint, test, test:e2e and build. Run Go formatting, go vet ./... and go test ./... from the Go module. Keep version-sensitive commands out of scripts until verified.

## Binding verification

Inspect the installed generator help and project tasks. Ensure development and production regeneration both use interface mode. Record the verified command and configuration in README. Regenerate from Go declarations, inspect a representative exported DTO and typecheck a plain object against it. Verify the native round trip preserves false, zero, empty strings and arrays. If generation emits DTO classes, correct the generator configuration and regenerate. Never patch generated files.
