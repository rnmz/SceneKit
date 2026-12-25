<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { storeToRefs } from "pinia";

import type { Scene } from "../../bindings/scenekit/internal/project";
import * as commands from "../domain/commands";
import { effectiveDialogueStyle } from "../domain/dialogue";
import {
  ELEMENT_KINDS,
  elementDependentNodes,
  elementKindLabel,
  isElementKind,
  type ElementKind,
} from "../domain/elements";
import { formatInitial } from "../domain/project";
import { useWorkspaceStore } from "../stores/app";
import { useEditorStore } from "../stores/editor";
import type { IconName } from "./icons";
import InspectorPanel from "./InspectorPanel.vue";
import SceneCanvas from "./SceneCanvas.vue";
import ScenePreview from "./ScenePreview.vue";
import UiIcon from "./UiIcon.vue";

const workspace = useWorkspaceStore();
const editor = useEditorStore();
const { project, assetHandles, missingAssetIds } = storeToRefs(workspace);
const { selectedSceneId, selectedTarget } = storeToRefs(editor);

const scenes = computed(() => project.value?.scenes ?? []);
const activeScene = computed<Scene | null>(() => {
  if (!project.value) {
    return null;
  }
  const list = project.value.scenes ?? [];
  return list.find((scene) => scene.id === selectedSceneId.value) ?? list[0] ?? null;
});
const dialogueStyle = computed(() =>
  project.value ? effectiveDialogueStyle(project.value.dialogueStyle, project.value.resolution) : null,
);
const layersFrontToBack = computed(() => [...(activeScene.value?.elements ?? [])].reverse());
const variableRows = computed(() => {
  if (!project.value || !activeScene.value) {
    return [];
  }
  return [
    ...(project.value.variables ?? []).map((variable) => ({
      id: variable.id,
      name: variable.name,
      type: variable.type,
      initial: formatInitial(variable.initial),
      scope: "Story",
    })),
    ...(activeScene.value.variables ?? []).map((variable) => ({
      id: variable.id,
      name: variable.name,
      type: variable.type,
      initial: formatInitial(variable.initial),
      scope: activeScene.value?.name ?? "Scene",
    })),
  ];
});

const fontFamilies = ref<Record<string, string>>({});
const loadedFonts = new Map<string, string>();
const dialogueFontFamily = computed(() => {
  const fontAssetId = dialogueStyle.value?.fontAssetId;
  return fontAssetId ? fontFamilies.value[fontAssetId] ?? null : null;
});

async function loadStoryFonts(): Promise<void> {
  if (!project.value) {
    return;
  }
  if (typeof FontFace === "undefined" || typeof document === "undefined" || !document.fonts) {
    return;
  }
  const next: Record<string, string> = {};
  for (const asset of project.value.assets ?? []) {
    if (asset.kind !== "font") {
      continue;
    }
    const url = assetHandles.value[asset.id];
    if (!url) {
      continue;
    }
    const family = `SceneKitStory-${asset.id.replace(/[^A-Za-z0-9_-]/g, "")}`;
    if (loadedFonts.get(asset.id) !== url) {
      try {
        const fontSet = document.fonts as FontFaceSet & {
          add(face: FontFace): void;
          delete(face: FontFace): boolean;
          forEach(callback: (face: FontFace) => void): void;
        };
        const stale: FontFace[] = [];
        fontSet.forEach((face) => {
          if (face.family.replace(/^['"]|['"]$/g, "") === family) {
            stale.push(face);
          }
        });
        const face = new FontFace(family, `url("${url}")`);
        await face.load();
        for (const previous of stale) {
          fontSet.delete(previous);
        }
        fontSet.add(face);
        loadedFonts.set(asset.id, url);
      } catch {
        continue;
      }
    }
    next[asset.id] = family;
  }
  fontFamilies.value = next;
}

function iconForKind(kind: string): IconName {
  return isElementKind(kind) ? kind : "panel";
}

function toggleDialogueVisibility(): void {
  if (!project.value || !dialogueStyle.value) {
    return;
  }
  workspace.applyCommand((current) =>
    commands.updateDialogueStyle(current, { visible: !dialogueStyle.value?.visible }),
  );
}

function toggleElementVisible(element: { id: string; visible: boolean }): void {
  const scene = activeScene.value;
  if (!scene) {
    return;
  }
  workspace.applyCommand((current) =>
    commands.updateElement(current, scene.id, element.id, { visible: !element.visible }),
  );
}

function toggleElementLocked(element: { id: string; locked: boolean }): void {
  const scene = activeScene.value;
  if (!scene) {
    return;
  }
  workspace.applyCommand((current) =>
    commands.updateElement(current, scene.id, element.id, { locked: !element.locked }),
  );
}

function onAddScene(): void {
  const sceneId = workspace.addScene();
  if (sceneId) {
    editor.selectScene(sceneId);
  }
}

function onAddElement(kind: ElementKind): void {
  const scene = activeScene.value;
  if (!scene) {
    return;
  }
  const created = workspace.createElement(scene.id, kind);
  if (created) {
    editor.selectTarget(created.id);
  }
}

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  const tag = target.tagName;
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable;
}

function onWindowKeyDown(event: KeyboardEvent): void {
  if (isEditableTarget(event.target)) {
    return;
  }
  if (typeof document !== "undefined" && document.querySelector("[role='dialog'][aria-modal='true']")) {
    return;
  }
  const key = event.key.toLowerCase();
  const mod = event.ctrlKey || event.metaKey;
  const scene = activeScene.value;
  if (mod && key === "s") {
    event.preventDefault();
    if (workspace.dirty) {
      void workspace.save();
    }
    return;
  }
  if (mod && key === "z") {
    event.preventDefault();
    if (event.shiftKey) {
      workspace.redo();
    } else {
      workspace.undo();
    }
    return;
  }
  if (mod && key === "y") {
    event.preventDefault();
    workspace.redo();
    return;
  }
  if (mod && key === "d") {
    const target = editor.selectedTarget;
    if (scene && target && target !== "dialogue") {
      event.preventDefault();
      const copy = workspace.duplicateElement(scene.id, target);
      if (copy) {
        editor.selectTarget(copy.id);
      }
    }
    return;
  }
  if (key === "delete" || key === "backspace") {
    const target = editor.selectedTarget;
    if (scene && target && target !== "dialogue") {
      const element = (scene.elements ?? []).find((candidate) => candidate.id === target);
      if (element) {
        event.preventDefault();
        const dependents = elementDependentNodes(scene, element.id);
        const message =
          dependents.length > 0
            ? `Delete "${element.name}"? ${dependents.length} graph node${dependents.length === 1 ? "" : "s"} reference it and will be removed too.`
            : `Delete "${element.name}"?`;
        if (
          window.confirm(message) &&
          workspace.applyCommand((current) => commands.deleteElement(current, scene.id, element.id))
        ) {
          editor.selectTarget(null);
        }
      }
    }
    return;
  }
  if (key === "f") {
    event.preventDefault();
    editor.fit();
  }
}

watch(
  [() => project.value?.scenes, selectedSceneId, selectedTarget, () => activeScene.value?.elements],
  () => {
    if (!project.value) {
      return;
    }
    const list = project.value.scenes ?? [];
    if (list.length === 0) {
      return;
    }
    const active = list.find((scene) => scene.id === selectedSceneId.value) ?? list[0];
    if (selectedSceneId.value !== active.id) {
      editor.selectScene(active.id);
      return;
    }
    const target = selectedTarget.value;
    if (target && target !== "dialogue" && !(active.elements ?? []).some((element) => element.id === target)) {
      editor.selectTarget(null);
    }
  },
  { immediate: true, deep: true },
);

watch(
  [() => assetHandles.value, () => project.value?.assets],
  () => {
    void loadStoryFonts();
  },
  { immediate: true, deep: true },
);

onMounted(() => {
  window.addEventListener("keydown", onWindowKeyDown);
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", onWindowKeyDown);
});
</script>

<template>
  <div v-if="project && activeScene && dialogueStyle" class="studio">
    <aside class="studio-left" aria-label="Scenes, layers and variables">
      <section class="rail-section">
        <div class="section-head">
          <h3>Scenes · {{ String(scenes.length).padStart(2, "0") }}</h3>
          <button class="icon-btn" type="button" title="Add scene" aria-label="Add scene" @click="onAddScene">
            <UiIcon name="plus" />
          </button>
        </div>
        <div class="scene-list">
          <button
            v-for="(sceneItem, index) in scenes"
            :key="sceneItem.id"
            type="button"
            class="scene-item"
            :class="{ active: sceneItem.id === activeScene.id }"
            :aria-pressed="sceneItem.id === activeScene.id"
            @click="editor.selectScene(sceneItem.id)"
          >
            <span class="scene-thumb">
              <ScenePreview :scene="sceneItem" :resolution="project.resolution" :asset-handles="assetHandles" />
            </span>
            <span class="scene-item-text">
              <strong>{{ sceneItem.name }}</strong>
              <small>Scene {{ String(index + 1).padStart(2, "0") }}</small>
            </span>
          </button>
        </div>
      </section>

      <section class="rail-section">
        <div class="section-head">
          <h3>Layers</h3>
        </div>
        <div class="layer-list">
          <div class="layer-row" :class="{ active: editor.selectedTarget === 'dialogue' }">
            <button class="layer-main" type="button" @click="editor.selectTarget('dialogue')">
              <UiIcon name="dialogue" />
              <span>Dialogue</span>
            </button>
            <button
              class="icon-btn"
              type="button"
              :title="dialogueStyle.visible ? 'Hide dialogue' : 'Show dialogue'"
              :aria-label="dialogueStyle.visible ? 'Hide dialogue' : 'Show dialogue'"
              @click="toggleDialogueVisibility"
            >
              <UiIcon :name="dialogueStyle.visible ? 'eye' : 'eyeOff'" />
            </button>
          </div>
          <div
            v-for="element in layersFrontToBack"
            :key="element.id"
            class="layer-row"
            :class="{ active: editor.selectedTarget === element.id }"
          >
            <button
              class="layer-main"
              type="button"
              :title="`${elementKindLabel(element.kind)}: ${element.name}`"
              @click="editor.selectTarget(element.id)"
            >
              <UiIcon :name="iconForKind(element.kind)" />
              <span>{{ element.name }}</span>
            </button>
            <button
              class="icon-btn"
              type="button"
              :title="element.visible ? 'Hide layer' : 'Show layer'"
              :aria-label="element.visible ? `Hide ${element.name}` : `Show ${element.name}`"
              @click="toggleElementVisible(element)"
            >
              <UiIcon :name="element.visible ? 'eye' : 'eyeOff'" />
            </button>
            <button
              class="icon-btn"
              type="button"
              :title="element.locked ? 'Unlock layer' : 'Lock layer'"
              :aria-label="element.locked ? `Unlock ${element.name}` : `Lock ${element.name}`"
              @click="toggleElementLocked(element)"
            >
              <UiIcon :name="element.locked ? 'lock' : 'unlock'" />
            </button>
          </div>
        </div>
        <div class="add-layer-grid" aria-label="Add layer">
          <button
            v-for="kind in ELEMENT_KINDS"
            :key="kind"
            class="btn btn-quiet"
            type="button"
            :title="`Add ${elementKindLabel(kind)}`"
            @click="onAddElement(kind)"
          >
            <UiIcon :name="kind" />{{ elementKindLabel(kind) }}
          </button>
        </div>
      </section>

      <section class="rail-section">
        <div class="section-head">
          <h3>Variables</h3>
          <span class="pill">{{ variableRows.length }}</span>
        </div>
        <p v-if="variableRows.length === 0" class="muted">No variables yet.</p>
        <div v-else class="variable-list">
          <div v-for="variable in variableRows" :key="variable.id" class="variable-item">
            <strong>{{ variable.name }}</strong>
            <small>
              {{ variable.type
              }}<template v-if="variable.scope !== 'Story'"> · {{ variable.scope }}</template> · {{ variable.initial }}
            </small>
          </div>
        </div>
      </section>
    </aside>

    <section class="studio-center">
      <div class="studio-tools">
        <UiIcon name="panel" />
        <span class="tool-crumb">{{ project.name }}</span>
        <span class="tool-sep">/</span>
        <span class="tool-crumb">{{ activeScene.name }}</span>
        <div class="grow"></div>
        <button class="icon-btn" type="button" title="Zoom out" aria-label="Zoom out" @click="editor.zoomBy(-10)">
          <UiIcon name="minus" />
        </button>
        <span class="zoom-value">{{ editor.zoom }}%</span>
        <button class="icon-btn" type="button" title="Zoom in" aria-label="Zoom in" @click="editor.zoomBy(10)">
          <UiIcon name="plus" />
        </button>
        <button class="icon-btn" type="button" title="Fit canvas · F" aria-label="Fit canvas" @click="editor.fit()">
          <UiIcon name="fit" />
        </button>
      </div>
      <SceneCanvas
        :project="project"
        :scene="activeScene"
        :asset-handles="assetHandles"
        :missing-asset-ids="missingAssetIds"
        :font-family="dialogueFontFamily"
        :animation-key="editor.animationKey"
      />
    </section>

    <aside class="studio-right" aria-label="Inspector">
      <InspectorPanel
        :project="project"
        :scene="activeScene"
        :asset-handles="assetHandles"
        :missing-asset-ids="missingAssetIds"
      />
    </aside>
  </div>
</template>
