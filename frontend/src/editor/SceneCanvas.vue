<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";

import type { DialogueStyle, Element, Project, Scene } from "../../bindings/scenekit/internal/project";
import * as commands from "../domain/commands";
import type { ElementChanges } from "../domain/commands";
import { dialogueLine, effectiveDialogueStyle } from "../domain/dialogue";
import { useWorkspaceStore } from "../stores/app";
import { useEditorStore } from "../stores/editor";
import DialogueBox from "./DialogueBox.vue";
import SceneElementView from "./SceneElementView.vue";

const props = defineProps<{
  project: Project;
  scene: Scene;
  assetHandles: Record<string, string>;
  missingAssetIds: Record<string, boolean>;
  fontFamily?: string | null;
  animationKey: number;
}>();

const workspace = useWorkspaceStore();
const editor = useEditorStore();

interface Geometry {
  x: number;
  y: number;
  width: number;
  height: number;
}

interface PreviewState extends Geometry {
  target: "element" | "dialogue";
  elementId?: string;
}

interface DragState {
  kind: "move" | "resize";
  target: "element" | "dialogue";
  elementId?: string;
  handle?: string;
  pointerId: number;
  startX: number;
  startY: number;
  scale: number;
  origin: Geometry;
  moved: boolean;
}

const HANDLES = ["nw", "n", "ne", "e", "se", "s", "sw", "w"] as const;

const fieldRef = ref<HTMLElement | null>(null);
const artboardRef = ref<HTMLElement | null>(null);
const fieldWidth = ref(800);
const fieldHeight = ref(500);
const preview = ref<PreviewState | null>(null);
let drag: DragState | null = null;
let observer: ResizeObserver | null = null;

const resolution = computed(() => props.project.resolution);
const dialogueStyle = computed<DialogueStyle>(() => effectiveDialogueStyle(props.project.dialogueStyle, resolution.value));
const line = computed(() => dialogueLine(props.scene));
const previewLine = computed(() =>
  line.value.nodeId
    ? { speaker: line.value.speaker, text: line.value.text }
    : { speaker: "Dialogue", text: "Add a dialogue line to preview this scene's dialogue." },
);

const fitScale = computed(() => {
  const padding = 36;
  const availableWidth = Math.max(120, fieldWidth.value - padding * 2);
  const availableHeight = Math.max(90, fieldHeight.value - padding * 2);
  return Math.min(availableWidth / resolution.value.width, availableHeight / resolution.value.height);
});
const scale = computed(() => fitScale.value * (editor.zoom / 100));
const artboardStyle = computed(() => ({
  width: `${resolution.value.width * scale.value}px`,
  height: `${resolution.value.height * scale.value}px`,
}));

const visibleElements = computed(() => (props.scene.elements ?? []).filter((element) => element.visible));
const renderedElements = computed(() =>
  visibleElements.value.map((element) => {
    const geometry =
      preview.value?.target === "element" && preview.value.elementId === element.id
        ? preview.value
        : { x: element.x, y: element.y, width: element.width, height: element.height };
    return { element, geometry };
  }),
);

const dialogueGeometry = computed<Geometry>(() => {
  const style = dialogueStyle.value;
  return { x: style.x, y: style.y, width: style.width, height: style.height };
});
const dialogueRenderGeometry = computed<Geometry>(() =>
  preview.value?.target === "dialogue" ? preview.value : dialogueGeometry.value,
);

const selectedElement = computed<Element | null>(() => {
  const target = editor.selectedTarget;
  if (!target || target === "dialogue") {
    return null;
  }
  return (props.scene.elements ?? []).find((element) => element.id === target) ?? null;
});
const selectedGeometry = computed<Geometry | null>(() => {
  if (editor.selectedTarget === "dialogue") {
    return dialogueStyle.value.visible ? dialogueRenderGeometry.value : null;
  }
  if (!selectedElement.value || !selectedElement.value.visible) {
    return null;
  }
  const geometry =
    preview.value?.target === "element" && preview.value.elementId === selectedElement.value.id
      ? preview.value
      : selectedElement.value;
  return { x: geometry.x, y: geometry.y, width: geometry.width, height: geometry.height };
});
const canResize = computed(() => {
  if (editor.selectedTarget === "dialogue") {
    return true;
  }
  return Boolean(selectedElement.value && !selectedElement.value.locked);
});
const frameStyle = computed(() =>
  selectedGeometry.value
    ? {
        left: `${selectedGeometry.value.x * scale.value}px`,
        top: `${selectedGeometry.value.y * scale.value}px`,
        width: `${selectedGeometry.value.width * scale.value}px`,
        height: `${selectedGeometry.value.height * scale.value}px`,
      }
    : undefined,
);
const dialogueWrapperStyle = computed(() => {
  const geometry = dialogueRenderGeometry.value;
  return {
    left: `${geometry.x * scale.value}px`,
    top: `${geometry.y * scale.value}px`,
    width: `${geometry.width * scale.value}px`,
    height: `${geometry.height * scale.value}px`,
    opacity: dialogueStyle.value.opacity,
  };
});
const dialogueSkinUrl = computed(() =>
  dialogueStyle.value.boxAssetId ? props.assetHandles[dialogueStyle.value.boxAssetId] ?? null : null,
);
const showEmptyHint = computed(() => visibleElements.value.length === 0 && !dialogueStyle.value.visible);

function assetUrlFor(element: Element): string | null {
  const assetId = element.props?.assetId;
  return typeof assetId === "string" && assetId ? props.assetHandles[assetId] ?? null : null;
}
function assetMissingFor(element: Element): boolean {
  const assetId = element.props?.assetId;
  return typeof assetId === "string" && assetId.length > 0 && !props.assetHandles[assetId];
}

function onKeyDownWhileDragging(event: KeyboardEvent): void {
  if (event.key === "Escape" && drag) {
    event.preventDefault();
    cancelDrag();
  }
}

function startDrag(
  state: Omit<DragState, "pointerId" | "startX" | "startY" | "scale" | "moved">,
  event: PointerEvent,
): void {
  if (event.button !== 0) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  drag = {
    ...state,
    pointerId: event.pointerId,
    startX: event.clientX,
    startY: event.clientY,
    scale: scale.value,
    moved: false,
  };
  artboardRef.value?.setPointerCapture(event.pointerId);
  window.addEventListener("keydown", onKeyDownWhileDragging);
}

function cancelDrag(): void {
  if (drag) {
    try {
      artboardRef.value?.releasePointerCapture(drag.pointerId);
    } catch {
      // Pointer capture was already released by the browser.
    }
  }
  drag = null;
  preview.value = null;
  window.removeEventListener("keydown", onKeyDownWhileDragging);
}

function finishDrag(commit: boolean): void {
  const current = drag;
  if (!current) {
    return;
  }
  const result = preview.value;
  const pointerId = current.pointerId;
  drag = null;
  preview.value = null;
  window.removeEventListener("keydown", onKeyDownWhileDragging);
  try {
    artboardRef.value?.releasePointerCapture(pointerId);
  } catch {
    // Pointer capture was already released by the browser.
  }
  if (!commit || !current.moved || !result) {
    return;
  }
  const sceneId = props.scene.id;
  if (current.target === "element" && current.elementId) {
    const elementId = current.elementId;
    const changes: ElementChanges = { x: result.x, y: result.y, width: result.width, height: result.height };
    workspace.applyCommand((project) => commands.updateElement(project, sceneId, elementId, changes));
  } else if (current.target === "dialogue") {
    workspace.applyCommand((project) =>
      commands.updateDialogueStyle(project, {
        x: result.x,
        y: result.y,
        width: result.width,
        height: result.height,
      }),
    );
  }
}

function onElementPointerDown(event: PointerEvent, element: Element): void {
  if (event.button !== 0) {
    return;
  }
  editor.selectTarget(element.id);
  if (element.locked) {
    return;
  }
  startDrag(
    {
      kind: "move",
      target: "element",
      elementId: element.id,
      origin: { x: element.x, y: element.y, width: element.width, height: element.height },
    },
    event,
  );
}

function onDialoguePointerDown(event: PointerEvent): void {
  if (event.button !== 0) {
    return;
  }
  editor.selectTarget("dialogue");
  const style = dialogueStyle.value;
  startDrag(
    {
      kind: "move",
      target: "dialogue",
      origin: { x: style.x, y: style.y, width: style.width, height: style.height },
    },
    event,
  );
}

function beginResize(event: PointerEvent, handle: string): void {
  if (event.button !== 0) {
    return;
  }
  const geometry = selectedGeometry.value;
  if (!geometry) {
    return;
  }
  if (editor.selectedTarget !== "dialogue" && selectedElement.value?.locked) {
    return;
  }
  const target = editor.selectedTarget === "dialogue" ? "dialogue" : "element";
  startDrag(
    {
      kind: "resize",
      target,
      elementId: target === "element" ? editor.selectedTarget ?? undefined : undefined,
      handle,
      origin: geometry,
    },
    event,
  );
}

function onPointerMove(event: PointerEvent): void {
  const current = drag;
  if (!current || event.pointerId !== current.pointerId) {
    return;
  }
  const dx = (event.clientX - current.startX) / current.scale;
  const dy = (event.clientY - current.startY) / current.scale;
  const origin = current.origin;
  let next: Geometry;
  if (current.kind === "move") {
    next = {
      x: Math.round(origin.x + dx),
      y: Math.round(origin.y + dy),
      width: origin.width,
      height: origin.height,
    };
  } else {
    const minSize = Math.max(4, 8 / current.scale);
    let x = origin.x;
    let y = origin.y;
    let width = origin.width;
    let height = origin.height;
    const handle = current.handle ?? "";
    if (handle.includes("e")) {
      width = Math.max(minSize, origin.width + dx);
    }
    if (handle.includes("s")) {
      height = Math.max(minSize, origin.height + dy);
    }
    if (handle.includes("w")) {
      width = Math.max(minSize, origin.width - dx);
      x = origin.x + (origin.width - width);
    }
    if (handle.includes("n")) {
      height = Math.max(minSize, origin.height - dy);
      y = origin.y + (origin.height - height);
    }
    next = {
      x: Math.round(x),
      y: Math.round(y),
      width: Math.max(1, Math.round(width)),
      height: Math.max(1, Math.round(height)),
    };
  }
  current.moved =
    next.x !== origin.x || next.y !== origin.y || next.width !== origin.width || next.height !== origin.height;
  preview.value =
    current.target === "element"
      ? { target: "element", elementId: current.elementId, ...next }
      : { target: "dialogue", ...next };
}

function onPointerUp(event: PointerEvent): void {
  if (!drag || event.pointerId !== drag.pointerId) {
    return;
  }
  finishDrag(true);
}

function onPointerCancel(event: PointerEvent): void {
  if (!drag || event.pointerId !== drag.pointerId) {
    return;
  }
  finishDrag(false);
}

function onLostPointerCapture(): void {
  if (drag) {
    finishDrag(false);
  }
}

function onBackgroundPointerDown(event: PointerEvent): void {
  if (event.button !== 0) {
    return;
  }
  editor.selectTarget(null);
}

onMounted(() => {
  const field = fieldRef.value;
  if (!field) {
    return;
  }
  const update = (): void => {
    fieldWidth.value = field.clientWidth;
    fieldHeight.value = field.clientHeight;
  };
  update();
  if (typeof ResizeObserver !== "undefined") {
    observer = new ResizeObserver(update);
    observer.observe(field);
  }
});

onBeforeUnmount(() => {
  observer?.disconnect();
  window.removeEventListener("keydown", onKeyDownWhileDragging);
});

watch(
  () => props.scene.id,
  () => {
    cancelDrag();
    preview.value = null;
  },
);
</script>

<template>
  <div ref="fieldRef" class="canvas-field" @pointerdown.self="onBackgroundPointerDown">
    <div
      ref="artboardRef"
      class="artboard"
      :style="artboardStyle"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
      @pointercancel="onPointerCancel"
      @lostpointercapture="onLostPointerCapture"
    >
      <div class="artboard-content" @pointerdown.self="onBackgroundPointerDown">
        <SceneElementView
          v-for="item in renderedElements"
          :key="item.element.id"
          :element="{ ...item.element, ...item.geometry }"
          :scale="scale"
          :asset-url="assetUrlFor(item.element)"
          :asset-missing="assetMissingFor(item.element)"
          @pointerdown="onElementPointerDown($event, item.element)"
        />
        <div
          v-if="dialogueStyle.visible"
          class="dialogue-wrap"
          :style="dialogueWrapperStyle"
          @pointerdown="onDialoguePointerDown"
        >
          <DialogueBox
            :key="`${scene.id}-${animationKey}`"
            :style="dialogueStyle"
            :scale="scale"
            :speaker="previewLine.speaker"
            :text="previewLine.text"
            :skin-url="dialogueSkinUrl"
            :font-family="fontFamily"
            :animate="animationKey > 0"
          />
        </div>
        <div v-if="showEmptyHint" class="artboard-empty">
          Add a layer or show the dialogue box to begin this scene.
        </div>
      </div>
      <div v-if="selectedGeometry" class="selection-frame" :style="frameStyle" aria-hidden="true">
        <template v-if="canResize">
          <span
            v-for="handle in HANDLES"
            :key="handle"
            class="resize-handle"
            :class="`handle-${handle}`"
            @pointerdown.stop="beginResize($event, handle)"
          ></span>
        </template>
      </div>
    </div>
  </div>
</template>
