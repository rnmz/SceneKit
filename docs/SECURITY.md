# Local trust boundary

Treat project data, file selections, metadata and media as untrusted. Keep native privileges narrow. Do not bind a general filesystem service.

- Authorize roots through native selection. Reject absolute asset paths, parent traversal, drive-relative paths, UNC paths, alternate streams, NUL, ambiguous separators and platform-reserved names. Enforce containment by path components after normalization.
- Reject symlink, junction or reparse-point escapes including intermediate directories. Validate destination parents and use root-scoped filesystem operations supported by the selected toolchain. Test replacement races and prefix collisions. Fail closed when containment cannot be established.
- Serve only registered asset IDs for the active workspace. Restrict resource requests to permitted local content. No remote navigation, raw HTML, script evaluation, shell execution from story data or user-provided CSS injection.
- Check suffix, observed content and decoder compatibility. Bound input bytes, JSON depth, collection sizes and image dimensions before expensive processing. Document chosen limits and test both sides. Never inline untrusted SVG. Require a reviewed safe static subset or safe rasterization before enabling SVG. Reject scripts, external references and active content.
- Keep diagnostic logs local. Avoid raw story text, full machine paths or imported content in telemetry and reports. Test with disposable directories and synthetic fixtures.
