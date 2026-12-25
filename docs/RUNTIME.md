# Playback state machine

## State and events

Maintain runId, visitToken, active visit and node IDs, variable maps, runtime element overrides, line index, pending interaction token, status and a bounded trace. Status is idle, running, awaitingAdvance, awaitingChoice, awaitingClick, awaitingTimer, awaitingVideo, ended or faulted. Keep editor history separate.

Start initializes project values and enters the selected visit or story.startId. Direct preview initializes project defaults and may accept explicitly typed debug overrides. Show that prior visits were skipped. If a scene has multiple visits, ask which route context to use. Restart discards all overrides unless explicitly reapplied.

## Interpreter algorithm

1. Receive Start, Advance, Select, Click, TimerDone, VideoDone, MediaFailed or Stop. Validate run and pending token before consuming suspended input. Ignore duplicate, stale and disallowed input. Stop is always available.
2. Resolve a node by ID. Emit a trace entry including visit, node, selected port and changed variable IDs. Never include full user content in logs.
3. Apply an atomic state change or enqueue an ordered effect. If waiting, issue a fresh token and return. Otherwise resolve the output immediately. Use an iterative loop with a maximum of 1,000 immediate steps per external event. Fault with recent node IDs on exhaustion.
4. On exit, invalidate the visit token, cancel visit resources, drop locals, resolve the visit port and evaluate any story branches. Enter the next visit with fresh locals even when revisiting the same definition.
5. On fault freeze progression, release active resources and expose graph location, message, restart and close. On stop dispose all resources and listeners. Late callbacks cannot revive a stopped run.

A choice consumes one selection only. Pointer events on choice controls must not also advance narration. A click handler owns the execution cursor until it exits or explicitly waits again. If no eligible target exists at waitForClick, fault with the relevant element IDs. Locks affect editor selection only. Any blocking interaction must remain operable using the keyboard.

## Debugging

Highlight the current node, last traversed edge and active visit in preview. Provide a read-only variable panel and a short trace. Keep breakpoints and live mutation outside the initial gate. Test that editor state remains byte-equivalent after both successful and aborted previews.
