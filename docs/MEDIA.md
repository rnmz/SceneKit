# Media behavior

Target PNG, JPG, JPEG, WebP, SVG and GIF images, MP3, WAV and OGG audio, MP4 and WebM video, and TTF fonts. A container extension alone does not establish playable codec support. Validate at import and test playback in the target WebView. Report platform gaps individually. Keep a relink action for unavailable media.

## Current import matrix (Phase 2)

`ImportAsset` validates a local regular file by suffix, content signature, byte bound and, for images and fonts, bounded header structure before copying it under a generated asset ID.

| Kind | Accepted formats | MIME | Size bound | Extra validation |
| --- | --- | --- | --- | --- |
| image | PNG, JPEG, WebP, GIF | `image/png`, `image/jpeg`, `image/webp`, `image/gif` | 64 MiB | Decodes dimensions; width and height must be 1–16384. |
| audio | MP3, WAV, OGG | `audio/mpeg`, `audio/wav`, `audio/ogg` | 256 MiB | Container signature checked. Playback arrives in later phases. |
| video | MP4, WebM | `video/mp4`, `video/webm` | 2 GiB | Container signature checked. Playback arrives in later phases. |
| font | TTF | `font/ttf` | 20 MiB | sfnt/table directory structure checked; stored under `assets/fonts/` with `.ttf` suffix. |

SVG metadata is allowed by the v2 project schema, but SVG import is deferred because untrusted SVG must never be inlined; the current importer rejects SVG files with `UNSUPPORTED_MEDIA`. Missing or mismatched content returns `UNSUPPORTED_MEDIA`; oversized files return `UNSUPPORTED_MEDIA` with the kind limit; path or symlink escapes return `INVALID_PATH`.

Media is served only for registered asset IDs in the active workspace through `/scenekit-assets/<workspaceId>/<assetId>` with `X-Content-Type-Options: nosniff` and `Cache-Control: no-store`. Unknown IDs return 404 and non-GET/HEAD methods return 405. Staged imports are authorized immediately so a freshly imported asset resolves before the document is saved.

Volume is a number from 0 to 1. Durations use nonnegative integer milliseconds. Music uses one channel. Replaying the same active track updates its parameters without restarting or layering it. Replacing a track releases the old source after any fade. Stop is idempotent. One-shot sounds may overlap.

| Lifetime | Release rule |
| --- | --- |
| scene | Stop on exit from the current visit. |
| story | Survive visits until explicit stop, replacement or end of run. |
| event | Attach to the current interaction sequence. Release on the next accepted user interaction, visit exit or explicit stop, whichever comes first. |

Define an interaction sequence as the actions triggered by entry or a single accepted external user input. Automatic timer and media completions continue that sequence. Natural audio completion always releases the source. Stop, restart and close invalidate all handles. Use gain ramps for fades. Cancel old scheduled changes before applying replacements.

Video mode is fullscreen or inline. Inline playback targets a panel. Only one video plays at a time in MVP. A blocking video resumes once on ended or an explicit Skip action. Provide a visible user gesture if autoplay is denied. A failed blocking load offers Retry, Skip and Stop. Nonblocking failure warns without advancing a second time. Pause or dispose video, detach listeners, clear sources and revoke temporary URLs on exit.

Use locally authorized test assets. Keep large files out of repository history. Track active handles in tests and assert zero after repeated restart cycles.

## Dialogue assets

Import local PNG, JPEG, WebP or GIF box images and TTF fonts through the native asset service. Check content, size, containment, metadata and decoder errors. Store the image under `assets/images/` and the font under `assets/fonts/`; reference them from the project `dialogueStyle` record as `boxAssetId` and `fontAssetId`. Use a scoped font family per asset ID (`SceneKitStory-<sanitized asset ID>`), reloading only when the asset handle changes and replacing stale faces for that family. Dispose loaded faces and handles when switching projects. No system font installation or remote font requests. Missing assets show a fallback and relink action. Share style rendering and entrance timing across editor and playback. Cancel transitions on skip, restart and visit change. Respect reduced motion; imported story fonts affect story content only, never editor chrome.
