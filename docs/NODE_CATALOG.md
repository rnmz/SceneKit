# Required node catalog

Use these exact kind values. Parentheses list data fields. Empty parentheses mean an empty object. Every ordinary action has one next port. Roots have no input. Terminal nodes have no output. All other nodes have one execution input. A missing required output blocks preview. Show author-facing English labels instead of raw kind names.

## Story only

| Kind and data | Result |
| --- | --- |
| visit(sceneId) | Instantiate scene locals and visual state. Route using the emitted exit ID. |
| ending(title) | Stop execution, release media, show title and offer restart. |

## Shared

| Kind and data | Result |
| --- | --- |
| branch(condition) | Evaluate once. Select port true or false as a string. |

## Scene roots and control

| Kind and data | Result |
| --- | --- |
| enter() | Begin each visit once. Continue on next. |
| click(elementId) | On a matching armed click, continue on next. |
| waitForClick() | Suspend and arm visible bound targets. No outgoing port. A matching click transfers control to its root. |
| wait(ms) | Positive integer milliseconds. Suspend until the current timer completes. |
| exit(exitId) | End the visit and emit its declared exit ID. |
| modify(variableId, operation, value?) | Apply set, add, subtract, multiply, divide or toggle. Continue on next. |

Set requires a same-type literal. Arithmetic requires numbers. Toggle takes no value and accepts booleans only. Reject division by zero and leave the variable unchanged on failure. Use a single inspector with type-filtered operations.

## Narrative

| Kind and data | Result |
| --- | --- |
| dialogue(speaker, text) | Display one line and await Advance. |
| dialogueBlock(lines) | Display ordered lines one at a time. Advance after the last line follows next. |
| narration(text) | Display a line without the speaker label. |
| choice(prompt, options) | Pause. Recheck availability on selection. Resume via the selected option ID. |

Allow at least two authored options. Distinct nonempty option IDs are mandatory. Require an unconditional fallback or prove at least one option enabled for every state. At runtime report an actionable fault if no enabled option exists. Reordering options never rewires outputs.

## Presentation

| Kind and data | Result |
| --- | --- |
| show(elementId) | Set runtime visibility true. |
| hide(elementId) | Set runtime visibility false. |
| setText(elementId, text) | Replace text or button label for this visit. |
| setImage(elementId, assetId) | Replace image source on an image element. |
| setBackground(assetId) | Render an image behind the element stack. |
| playMusic(assetId, volume, loop, lifetime, fadeMs) | Start or reuse the music channel. |
| stopMusic(fadeMs) | Stop the active channel with optional fade. |
| playSound(assetId, volume, lifetime) | Start a one-shot effect. |
| playVideo(assetId, mode, waitForEnd, elementId?) | Play fullscreen or in a panel. Require a panel ID for inline mode. |

All presentation actions continue on next after successful dispatch except a blocking video, which waits for completion. Never suspend for the duration of a looping track. See MEDIA for late failures.

## Reserved for later design

Typed data wires, switch, random, parallel/join, custom events, subgraphs, countdown choices and cross-playthrough variables require separate versioned decisions. Do not expose unsupported nodes in the palette.

## Approved variable inspector

Use the editor labels integer, string and bool. Apply DOMAIN_MODEL version rules to Modify and Branch. On Choice, show an Add condition control per option with variable, compatible operator, typed literal and hidden or disabled behavior. Preserve at least one reachable fallback. Keep a separate action for changing a value along an outgoing route.
