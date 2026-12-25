<script setup lang="ts">
import { computed, ref, watch } from "vue";

import type { Asset, DialogueStyle, Element, Project, Scene } from "../../bindings/scenekit/internal/project";
import * as commands from "../domain/commands";
import type { ElementChanges, ReorderDirection } from "../domain/commands";
import {
  dialogueLine,
  dialoguePercent,
  effectiveDialogueStyle,
  ENTRANCE_PRESETS,
  isEntrancePreset,
  MAX_ENTRANCE_MS,
  MIN_ENTRANCE_MS,
  percentToLogical,
} from "../domain/dialogue";
import {
  elementDependentNodes,
  elementKindLabel,
  elementProps,
  FIT_MODES,
  isElementKind,
  sceneVariableNames,
  validateDialogueStyleDraft,
  validateElementDraft,
} from "../domain/elements";
import { validatePlaceholders } from "../domain/text";
import { useWorkspaceStore } from "../stores/app";
import { useEditorStore } from "../stores/editor";
import type { IconName } from "./icons";
import UiIcon from "./UiIcon.vue";

const props = defineProps<{
  project: Project;
  scene: Scene;
  assetHandles: Record<string, string>;
  missingAssetIds: Record<string, boolean>;
}>();

const workspace = useWorkspaceStore();
const editor = useEditorStore();

const fieldError = ref<{ field: string; message: string } | null>(null);

const resolution = computed(() => props.project.resolution);
const elements = computed(() => props.scene.elements ?? []);
const selectedElement = computed<Element | null>(() => {
  const target = editor.selectedTarget;
  if (!target || target === "dialogue") {
    return null;
  }
  return elements.value.find((element) => element.id === target) ?? null;
});
const elementPropsData = computed<Record<string, unknown>>(() =>
  selectedElement.value ? elementProps(selectedElement.value) : {},
);
const elementIndex = computed(() => elements.value.findIndex((element) => element.id === selectedElement.value?.id));
const dialogueStyle = computed(() => effectiveDialogueStyle(props.project.dialogueStyle, resolution.value));
const line = computed(() => dialogueLine(props.scene));
const scopeNames = computed(() => sceneVariableNames(props.project, props.scene));
const imageAssets = computed(() => (props.project.assets ?? []).filter((asset) => asset.kind === "image"));
const dialoguePercents = computed(() => ({
  x: dialoguePercent(dialogueStyle.value.x, resolution.value.width),
  y: dialoguePercent(dialogueStyle.value.y, resolution.value.height),
  width: dialoguePercent(dialogueStyle.value.width, resolution.value.width),
  height: dialoguePercent(dialogueStyle.value.height, resolution.value.height),
  opacity: Math.round(dialogueStyle.value.opacity * 100),
}));
const contextIcon = computed<IconName>(() => {
  if (editor.selectedTarget === "dialogue") {
    return "dialogue";
  }
  if (selectedElement.value && isElementKind(selectedElement.value.kind)) {
    return selectedElement.value.kind;
  }
  return "panel";
});
const contextLabel = computed(() => {
  if (editor.selectedTarget === "dialogue") {
    return "Dialogue";
  }
  return selectedElement.value ? elementKindLabel(selectedElement.value.kind) : "Scene";
});
const elementImageAssetId = computed(() => {
  const id = elementPropsData.value.assetId;
  return typeof id === "string" ? id : "";
});
const elementImageUnavailable = computed(
  () => Boolean(elementImageAssetId.value && findAsset(elementImageAssetId.value) && !props.assetHandles[elementImageAssetId.value]),
);
const boxUnavailable = computed(() =>
  Boolean(dialogueStyle.value.boxAssetId && findAsset(dialogueStyle.value.boxAssetId) && !props.assetHandles[dialogueStyle.value.boxAssetId]),
);
const fontUnavailable = computed(() =>
  Boolean(dialogueStyle.value.fontAssetId && findAsset(dialogueStyle.value.fontAssetId) && !props.assetHandles[dialogueStyle.value.fontAssetId]),
);
const boxLabel = computed(() => {
  const id = dialogueStyle.value.boxAssetId;
  if (!id) {
    return "Upload box image";
  }
  return findAsset(id)?.name ?? "Upload box image";
});
const fontLabel = computed(() => {
  const id = dialogueStyle.value.fontAssetId;
  if (!id) {
    return "Import TTF font";
  }
  return findAsset(id)?.name ?? "Import TTF font";
});

watch(
  [() => editor.selectedTarget, () => props.scene.id],
  () => {
    fieldError.value = null;
  },
);

function findAsset(assetId?: string | null): Asset | undefined {
  return (props.project.assets ?? []).find((asset) => asset.id === assetId);
}

function assetLabel(assetId: string): string {
  const asset = findAsset(assetId);
  if (!asset) {
    return "Missing asset";
  }
  return props.missingAssetIds[asset.id] || !props.assetHandles[asset.id] ? `${asset.name} (missing)` : asset.name;
}

function setFieldError(field: string, message: string): void {
  fieldError.value = { field, message };
}

function clearFieldError(): void {
  fieldError.value = null;
}

function inputValue(event: Event): string {
  return (event.target as HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement).value;
}

function cancelEdit(event: Event, current: string | number): void {
  const target = event.target as HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;
  target.value = String(current);
  target.blur();
}

function commitSceneName(event: Event): void {
  const name = inputValue(event).trim();
  if (!name) {
    setFieldError("scene.name", "Scene name is required.");
    return;
  }
  if ([...name].length > 120) {
    setFieldError("scene.name", "Scene name must be at most 120 characters.");
    return;
  }
  clearFieldError();
  workspace.renameScene(props.scene.id, name);
}

function commitElementChanges(changes: ElementChanges, field: string): boolean {
  const element = selectedElement.value;
  if (!element) {
    return false;
  }
  const candidate: Element = {
    ...element,
    ...(changes.name !== undefined ? { name: changes.name.trim() } : {}),
    ...(changes.x !== undefined ? { x: changes.x } : {}),
    ...(changes.y !== undefined ? { y: changes.y } : {}),
    ...(changes.width !== undefined ? { width: changes.width } : {}),
    ...(changes.height !== undefined ? { height: changes.height } : {}),
    ...(changes.opacity !== undefined ? { opacity: changes.opacity } : {}),
    ...(changes.visible !== undefined ? { visible: changes.visible } : {}),
    ...(changes.locked !== undefined ? { locked: changes.locked } : {}),
    ...(changes.props !== undefined ? { props: changes.props } : {}),
  };
  const error = validateElementDraft(candidate, props.project, props.scene);
  if (error) {
    setFieldError(field, error.message);
    return false;
  }
  clearFieldError();
  workspace.applyCommand((current) => commands.updateElement(current, props.scene.id, element.id, changes));
  return true;
}

function commitElementName(event: Event): void {
  commitElementChanges({ name: inputValue(event) }, "name");
}

function commitElementNumber(event: Event, field: "x" | "y" | "width" | "height" | "opacity"): void {
  const raw = inputValue(event).trim();
  const value = Number(raw);
  if (raw === "" || !Number.isFinite(value)) {
    setFieldError(field, "Enter a finite number.");
    return;
  }
  commitElementChanges({ [field]: value } as ElementChanges, field);
}

function commitElementOpacityPercent(event: Event): void {
  const value = Number(inputValue(event));
  if (!Number.isFinite(value)) {
    setFieldError("opacity", "Enter a finite number.");
    return;
  }
  commitElementChanges({ opacity: value / 100 }, "opacity");
}

function nextElementProps(): Record<string, unknown> {
  return { ...elementPropsData.value };
}

function commitTextProp(event: Event, key: "text" | "fontSize" | "color"): void {
  const raw = inputValue(event);
  const next = nextElementProps();
  if (key === "fontSize") {
    const value = Number(raw);
    if (raw.trim() === "" || !Number.isFinite(value)) {
      setFieldError("props.fontSize", "Font size must be a positive number.");
      return;
    }
    next.fontSize = value;
  } else if (key === "color") {
    next.color = raw.trim();
  } else {
    next.text = raw;
  }
  commitElementChanges({ props: next }, `props.${key}`);
}

function commitButtonProp(event: Event, key: "label" | "background" | "color"): void {
  const raw = inputValue(event);
  const next = nextElementProps();
  next[key] = key === "label" ? raw : raw.trim();
  commitElementChanges({ props: next }, `props.${key}`);
}

function commitPanelBackground(event: Event): void {
  const next = nextElementProps();
  next.background = inputValue(event).trim();
  commitElementChanges({ props: next }, "props.background");
}

function commitImageFit(event: Event): void {
  const next = nextElementProps();
  next.fit = inputValue(event);
  commitElementChanges({ props: next }, "props.fit");
}

function commitImageAsset(event: Event): void {
  const next = nextElementProps();
  const value = inputValue(event);
  if (value) {
    next.assetId = value;
  } else {
    delete next.assetId;
  }
  commitElementChanges({ props: next }, "props.assetId");
}

async function importImage(): Promise<void> {
  const element = selectedElement.value;
  if (!element) {
    return;
  }
  clearFieldError();
  await workspace.importImageForElement(props.scene.id, element.id);
}

async function relinkElementImage(): Promise<void> {
  if (elementImageAssetId.value) {
    clearFieldError();
    await workspace.relinkAssetFlow(elementImageAssetId.value);
  }
}

function moveElement(direction: ReorderDirection): void {
  const element = selectedElement.value;
  if (!element) {
    return;
  }
  clearFieldError();
  workspace.applyCommand((current) => commands.reorderElement(current, props.scene.id, element.id, direction));
}

function duplicateElement(): void {
  const element = selectedElement.value;
  if (!element) {
    return;
  }
  clearFieldError();
  const copy = workspace.duplicateElement(props.scene.id, element.id);
  if (copy) {
    editor.selectTarget(copy.id);
  }
}

function deleteElement(): void {
  const element = selectedElement.value;
  if (!element) {
    return;
  }
  const dependents = elementDependentNodes(props.scene, element.id);
  const message =
    dependents.length > 0
      ? `Delete "${element.name}"? ${dependents.length} graph node${dependents.length === 1 ? "" : "s"} reference it and will be removed too.`
      : `Delete "${element.name}"?`;
  if (!window.confirm(message)) {
    return;
  }
  clearFieldError();
  if (workspace.applyCommand((current) => commands.deleteElement(current, props.scene.id, element.id))) {
    editor.selectTarget(null);
  }
}

function commitDialogue(patch: Partial<DialogueStyle>, field: string): boolean {
  const candidate: DialogueStyle = { ...dialogueStyle.value, ...patch };
  const error = validateDialogueStyleDraft(candidate, props.project);
  if (error) {
    setFieldError(field, error.message);
    return false;
  }
  clearFieldError();
  workspace.applyCommand((current) => commands.updateDialogueStyle(current, patch));
  return true;
}

function commitDialoguePercent(event: Event, field: "x" | "y" | "width" | "height"): void {
  const raw = inputValue(event).trim();
  const value = Number(raw);
  if (raw === "" || !Number.isFinite(value)) {
    setFieldError(`dialogueStyle.${field}`, "Enter a percentage.");
    return;
  }
  const isSize = field === "width" || field === "height";
  if (value < 0 || value > 100 || (isSize && value <= 0)) {
    setFieldError(
      `dialogueStyle.${field}`,
      isSize ? "Use a value above 0 and up to 100." : "Use a value between 0 and 100.",
    );
    return;
  }
  const total = field === "x" || field === "width" ? resolution.value.width : resolution.value.height;
  commitDialogue({ [field]: percentToLogical(value, total) } as Partial<DialogueStyle>, `dialogueStyle.${field}`);
}

function commitDialogueOpacityPercent(event: Event): void {
  const value = Number(inputValue(event));
  if (!Number.isFinite(value)) {
    setFieldError("dialogueStyle.opacity", "Enter a finite number.");
    return;
  }
  commitDialogue({ opacity: value / 100 }, "dialogueStyle.opacity");
}

function commitDialogueOpacity(event: Event): void {
  const raw = inputValue(event).trim();
  const value = Number(raw);
  if (raw === "" || !Number.isFinite(value)) {
    setFieldError("dialogueStyle.opacity", "Enter a number between 0 and 1.");
    return;
  }
  commitDialogue({ opacity: value }, "dialogueStyle.opacity");
}

function commitDialogueEntrance(event: Event): void {
  const value = inputValue(event);
  if (!isEntrancePreset(value)) {
    setFieldError("dialogueStyle.entrance", "Choose an entrance effect.");
    return;
  }
  commitDialogue({ entrance: value }, "dialogueStyle.entrance");
}

function commitDialogueDuration(event: Event): void {
  const raw = inputValue(event).trim();
  const value = Number(raw);
  if (raw === "" || !Number.isFinite(value) || value < MIN_ENTRANCE_MS || value > MAX_ENTRANCE_MS) {
    setFieldError("dialogueStyle.durationMs", `Use a duration between ${MIN_ENTRANCE_MS} and ${MAX_ENTRANCE_MS} ms.`);
    return;
  }
  commitDialogue({ durationMs: Math.round(value) }, "dialogueStyle.durationMs");
}

function commitDialogueSpeaker(event: Event): void {
  const speaker = inputValue(event);
  clearFieldError();
  workspace.applyCommand((current) => commands.updateDialogueContent(current, props.scene.id, { speaker }));
}

function commitDialogueText(event: Event): void {
  const text = inputValue(event);
  const error = validatePlaceholders(text, scopeNames.value);
  if (error) {
    setFieldError("dialogue.text", error);
    return;
  }
  clearFieldError();
  workspace.applyCommand((current) => commands.updateDialogueContent(current, props.scene.id, { text }));
}

function addDialogueLine(): void {
  clearFieldError();
  workspace.addDialogueLine(props.scene.id);
}

async function importSkin(): Promise<void> {
  clearFieldError();
  if (await workspace.importDialogueSkin()) {
    editor.replayEntrance();
  }
}

async function importFont(): Promise<void> {
  clearFieldError();
  if (await workspace.importDialogueFont()) {
    editor.replayEntrance();
  }
}

function clearBox(): void {
  commitDialogue({ boxAssetId: "" }, "dialogueStyle.boxAssetId");
}

function clearFont(): void {
  commitDialogue({ fontAssetId: "" }, "dialogueStyle.fontAssetId");
}

async function relinkBox(): Promise<void> {
  if (dialogueStyle.value.boxAssetId) {
    clearFieldError();
    if (await workspace.relinkAssetFlow(dialogueStyle.value.boxAssetId)) {
      editor.replayEntrance();
    }
  }
}

async function relinkFont(): Promise<void> {
  if (dialogueStyle.value.fontAssetId) {
    clearFieldError();
    if (await workspace.relinkAssetFlow(dialogueStyle.value.fontAssetId)) {
      editor.replayEntrance();
    }
  }
}

function replayEntrance(): void {
  editor.replayEntrance();
}
</script>

<template>
  <div class="inspector">
    <section class="inspector-section">
      <h3>Inspector</h3>
      <div class="inspector-context">
        <span class="context-tile"><UiIcon :name="contextIcon" /></span>
        <strong>{{ contextLabel }}</strong>
      </div>
    </section>

    <template v-if="!selectedElement && editor.selectedTarget !== 'dialogue'">
      <section class="inspector-section">
        <h3>Scene</h3>
        <label class="field-label" for="scene-name">Scene name</label>
        <input
          id="scene-name"
          type="text"
          maxlength="120"
          :value="scene.name"
          @change="commitSceneName"
          @keydown.esc.prevent="cancelEdit($event, scene.name)"
        />
        <dl class="inspector-meta">
          <div><dt>Canvas</dt><dd>{{ resolution.width }} × {{ resolution.height }}</dd></div>
          <div><dt>Elements</dt><dd>{{ elements.length }}</dd></div>
          <div><dt>Graph nodes</dt><dd>{{ (scene.graph?.nodes ?? []).length }}</dd></div>
          <div><dt>Exits</dt><dd>{{ (scene.exits ?? []).length }}</dd></div>
        </dl>
        <p class="hint">Select a layer to edit its properties, or add one from Layers.</p>
      </section>
    </template>

    <template v-else-if="selectedElement">
      <section class="inspector-section">
        <h3>Layer</h3>
        <label class="field-label" for="element-name">Name</label>
        <input
          id="element-name"
          type="text"
          maxlength="120"
          :value="selectedElement.name"
          @change="commitElementName"
          @keydown.esc.prevent="cancelEdit($event, selectedElement.name)"
        />
      </section>

      <section v-if="selectedElement.kind === 'text'" class="inspector-section">
        <h3>Content</h3>
        <label class="field-label" for="element-text">Text</label>
        <textarea
          id="element-text"
          rows="4"
          :value="String(elementPropsData.text ?? '')"
          @change="commitTextProp($event, 'text')"
          @keydown.esc.prevent="cancelEdit($event, String(elementPropsData.text ?? ''))"
        ></textarea>
        <div class="field-row">
          <div>
            <label class="field-label" for="element-font-size">Font size</label>
            <input
              id="element-font-size"
              type="number"
              min="1"
              step="1"
              :value="Number(elementPropsData.fontSize ?? 48)"
              @change="commitTextProp($event, 'fontSize')"
              @keydown.esc.prevent="cancelEdit($event, Number(elementPropsData.fontSize ?? 48))"
            />
          </div>
          <div>
            <label class="field-label" for="element-color">Color</label>
            <div class="color-field">
              <span class="color-swatch" :style="{ background: String(elementPropsData.color ?? 'transparent') }"></span>
              <input
                id="element-color"
                type="text"
                maxlength="7"
                :value="String(elementPropsData.color ?? '')"
                @change="commitTextProp($event, 'color')"
                @keydown.esc.prevent="cancelEdit($event, String(elementPropsData.color ?? ''))"
              />
            </div>
          </div>
        </div>
      </section>

      <section v-else-if="selectedElement.kind === 'button'" class="inspector-section">
        <h3>Content</h3>
        <label class="field-label" for="button-label">Label</label>
        <input
          id="button-label"
          type="text"
          :value="String(elementPropsData.label ?? '')"
          @change="commitButtonProp($event, 'label')"
          @keydown.esc.prevent="cancelEdit($event, String(elementPropsData.label ?? ''))"
        />
        <div class="field-row">
          <div>
            <label class="field-label" for="button-background">Background</label>
            <div class="color-field">
              <span class="color-swatch" :style="{ background: String(elementPropsData.background ?? 'transparent') }"></span>
              <input
                id="button-background"
                type="text"
                maxlength="7"
                :value="String(elementPropsData.background ?? '')"
                @change="commitButtonProp($event, 'background')"
                @keydown.esc.prevent="cancelEdit($event, String(elementPropsData.background ?? ''))"
              />
            </div>
          </div>
          <div>
            <label class="field-label" for="button-color">Text color</label>
            <div class="color-field">
              <span class="color-swatch" :style="{ background: String(elementPropsData.color ?? 'transparent') }"></span>
              <input
                id="button-color"
                type="text"
                maxlength="7"
                :value="String(elementPropsData.color ?? '')"
                @change="commitButtonProp($event, 'color')"
                @keydown.esc.prevent="cancelEdit($event, String(elementPropsData.color ?? ''))"
              />
            </div>
          </div>
        </div>
      </section>

      <section v-else-if="selectedElement.kind === 'image'" class="inspector-section">
        <h3>Image</h3>
        <label class="field-label" for="image-asset">Asset</label>
        <select id="image-asset" :value="elementImageAssetId" @change="commitImageAsset">
          <option value="">Unassigned</option>
          <option v-for="asset in imageAssets" :key="asset.id" :value="asset.id">{{ assetLabel(asset.id) }}</option>
        </select>
        <p v-if="elementImageUnavailable" class="warning-text">
          <UiIcon name="warning" :size="14" />
          <span>The image file is missing. Relink it or choose another asset.</span>
        </p>
        <div class="button-row">
          <button class="btn btn-quiet" type="button" :disabled="workspace.busy" @click="importImage">
            <UiIcon name="upload" /> Import image…
          </button>
          <button
            v-if="elementImageUnavailable"
            class="btn btn-quiet"
            type="button"
            :disabled="workspace.busy"
            @click="relinkElementImage"
          >
            <UiIcon name="reset" /> Relink
          </button>
        </div>
        <label class="field-label" for="image-fit">Fit</label>
        <select id="image-fit" :value="String(elementPropsData.fit ?? 'contain')" @change="commitImageFit">
          <option v-for="fit in FIT_MODES" :key="fit" :value="fit">{{ fit }}</option>
        </select>
      </section>

      <section v-else class="inspector-section">
        <h3>Appearance</h3>
        <label class="field-label" for="panel-background">Background</label>
        <div class="color-field">
          <span class="color-swatch" :style="{ background: String(elementPropsData.background ?? 'transparent') }"></span>
          <input
            id="panel-background"
            type="text"
            maxlength="7"
            :value="String(elementPropsData.background ?? '')"
            @change="commitPanelBackground"
            @keydown.esc.prevent="cancelEdit($event, String(elementPropsData.background ?? ''))"
          />
        </div>
      </section>

      <section class="inspector-section">
        <h3>Transform</h3>
        <div class="field-row">
          <div>
            <label class="field-label" for="element-x">X</label>
            <input
              id="element-x"
              type="number"
              step="1"
              :value="selectedElement.x"
              @change="commitElementNumber($event, 'x')"
              @keydown.esc.prevent="cancelEdit($event, selectedElement.x)"
            />
          </div>
          <div>
            <label class="field-label" for="element-y">Y</label>
            <input
              id="element-y"
              type="number"
              step="1"
              :value="selectedElement.y"
              @change="commitElementNumber($event, 'y')"
              @keydown.esc.prevent="cancelEdit($event, selectedElement.y)"
            />
          </div>
        </div>
        <div class="field-row">
          <div>
            <label class="field-label" for="element-width">Width</label>
            <input
              id="element-width"
              type="number"
              min="1"
              step="1"
              :value="selectedElement.width"
              @change="commitElementNumber($event, 'width')"
              @keydown.esc.prevent="cancelEdit($event, selectedElement.width)"
            />
          </div>
          <div>
            <label class="field-label" for="element-height">Height</label>
            <input
              id="element-height"
              type="number"
              min="1"
              step="1"
              :value="selectedElement.height"
              @change="commitElementNumber($event, 'height')"
              @keydown.esc.prevent="cancelEdit($event, selectedElement.height)"
            />
          </div>
        </div>
        <label class="field-label" for="element-opacity">Opacity</label>
        <div class="opacity-row">
          <input
            id="element-opacity"
            type="range"
            min="0"
            max="100"
            step="1"
            :value="Math.round(selectedElement.opacity * 100)"
            aria-label="Opacity percent"
            @change="commitElementOpacityPercent"
          />
          <input
            type="number"
            min="0"
            max="1"
            step="0.01"
            :value="selectedElement.opacity"
            aria-label="Opacity"
            @change="commitElementNumber($event, 'opacity')"
            @keydown.esc.prevent="cancelEdit($event, selectedElement.opacity)"
          />
        </div>
      </section>

      <section class="inspector-section">
        <h3>Arrange</h3>
        <div class="button-row">
          <button
            class="btn btn-quiet"
            type="button"
            title="Move up toward front"
            :disabled="elementIndex >= elements.length - 1"
            @click="moveElement('up')"
          >
            <UiIcon name="up" /> Move up
          </button>
          <button
            class="btn btn-quiet"
            type="button"
            title="Move down toward back"
            :disabled="elementIndex <= 0"
            @click="moveElement('down')"
          >
            <UiIcon name="down" /> Move down
          </button>
        </div>
        <div class="button-row">
          <button class="btn btn-quiet" type="button" title="Duplicate · Ctrl+D" @click="duplicateElement">
            <UiIcon name="copy" /> Duplicate
          </button>
          <button class="btn btn-danger" type="button" @click="deleteElement">
            <UiIcon name="trash" /> Delete
          </button>
        </div>
      </section>
    </template>

    <template v-else>
      <section class="inspector-section">
        <h3>Content</h3>
        <template v-if="line.nodeId">
          <label class="field-label" for="dialogue-speaker">Speaker</label>
          <input
            id="dialogue-speaker"
            type="text"
            :value="line.speaker"
            @change="commitDialogueSpeaker"
            @keydown.esc.prevent="cancelEdit($event, line.speaker)"
          />
          <label class="field-label" for="dialogue-text">Dialogue</label>
          <textarea
            id="dialogue-text"
            rows="4"
            :value="line.text"
            @change="commitDialogueText"
            @keydown.esc.prevent="cancelEdit($event, line.text)"
          ></textarea>
          <p class="hint">Placeholders like <code>{hasKey}</code> use story or scene variable names.</p>
        </template>
        <template v-else>
          <p class="muted">This scene has no dialogue line yet.</p>
          <button class="btn btn-quiet" type="button" @click="addDialogueLine">
            <UiIcon name="plus" /> Add dialogue line
          </button>
        </template>
      </section>

      <section class="inspector-section">
        <h3>Transform</h3>
        <div class="field-row">
          <div>
            <label class="field-label" for="dialogue-x">X %</label>
            <input
              id="dialogue-x"
              type="number"
              min="0"
              max="100"
              step="0.1"
              :value="dialoguePercents.x"
              @change="commitDialoguePercent($event, 'x')"
              @keydown.esc.prevent="cancelEdit($event, dialoguePercents.x)"
            />
          </div>
          <div>
            <label class="field-label" for="dialogue-y">Y %</label>
            <input
              id="dialogue-y"
              type="number"
              min="0"
              max="100"
              step="0.1"
              :value="dialoguePercents.y"
              @change="commitDialoguePercent($event, 'y')"
              @keydown.esc.prevent="cancelEdit($event, dialoguePercents.y)"
            />
          </div>
        </div>
        <div class="field-row">
          <div>
            <label class="field-label" for="dialogue-width">W %</label>
            <input
              id="dialogue-width"
              type="number"
              min="1"
              max="100"
              step="0.1"
              :value="dialoguePercents.width"
              @change="commitDialoguePercent($event, 'width')"
              @keydown.esc.prevent="cancelEdit($event, dialoguePercents.width)"
            />
          </div>
          <div>
            <label class="field-label" for="dialogue-height">H %</label>
            <input
              id="dialogue-height"
              type="number"
              min="1"
              max="100"
              step="0.1"
              :value="dialoguePercents.height"
              @change="commitDialoguePercent($event, 'height')"
              @keydown.esc.prevent="cancelEdit($event, dialoguePercents.height)"
            />
          </div>
        </div>
        <label class="field-label" for="dialogue-opacity">Opacity</label>
        <div class="opacity-row">
          <input
            id="dialogue-opacity"
            type="range"
            min="0"
            max="100"
            step="1"
            :value="dialoguePercents.opacity"
            aria-label="Dialogue opacity percent"
            @change="commitDialogueOpacityPercent"
          />
          <input
            type="number"
            min="0"
            max="1"
            step="0.01"
            :value="dialogueStyle.opacity"
            aria-label="Dialogue opacity"
            @change="commitDialogueOpacity"
            @keydown.esc.prevent="cancelEdit($event, dialogueStyle.opacity)"
          />
        </div>
      </section>

      <section class="inspector-section">
        <h3>Text box</h3>
        <button class="upload-btn" type="button" :disabled="workspace.busy" @click="importSkin">
          <UiIcon name="upload" /> {{ boxLabel }}
        </button>
        <button class="upload-btn" type="button" :disabled="workspace.busy" @click="importFont">
          <UiIcon name="upload" /> {{ fontLabel }}
        </button>
        <div v-if="boxUnavailable" class="warning-row">
          <span class="warning-text"><UiIcon name="warning" :size="14" /> Box image is missing.</span>
          <button class="btn btn-quiet" type="button" :disabled="workspace.busy" @click="relinkBox">
            <UiIcon name="reset" /> Relink
          </button>
        </div>
        <div v-if="fontUnavailable" class="warning-row">
          <span class="warning-text"><UiIcon name="warning" :size="14" /> Font file is missing.</span>
          <button class="btn btn-quiet" type="button" :disabled="workspace.busy" @click="relinkFont">
            <UiIcon name="reset" /> Relink
          </button>
        </div>
        <div class="button-row">
          <button class="btn btn-quiet" type="button" :disabled="!dialogueStyle.boxAssetId" @click="clearBox">
            Default box
          </button>
          <button class="btn btn-quiet" type="button" :disabled="!dialogueStyle.fontAssetId" @click="clearFont">
            Default font
          </button>
        </div>
        <p class="hint">Project-owned assets · saved with the project</p>
      </section>

      <section class="inspector-section">
        <h3>Entrance effect</h3>
        <div class="field-row">
          <select :value="dialogueStyle.entrance" aria-label="Entrance effect" @change="commitDialogueEntrance">
            <option v-for="preset in ENTRANCE_PRESETS" :key="preset" :value="preset">{{ preset }}</option>
          </select>
          <button class="btn btn-quiet" type="button" @click="replayEntrance">
            <UiIcon name="reset" /> Replay
          </button>
        </div>
        <label class="field-label" for="entrance-duration">Duration · {{ dialogueStyle.durationMs }} ms</label>
        <input
          id="entrance-duration"
          type="range"
          :min="MIN_ENTRANCE_MS"
          :max="MAX_ENTRANCE_MS"
          step="50"
          :value="dialogueStyle.durationMs"
          @change="commitDialogueDuration"
        />
      </section>
    </template>

    <p v-if="fieldError" class="field-error inspector-error" role="alert">{{ fieldError.message }}</p>
  </div>
</template>
