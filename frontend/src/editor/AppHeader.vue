<script setup lang="ts">
import { computed } from "vue";
import { storeToRefs } from "pinia";

import { useWorkspaceStore } from "../stores/app";
import { useEditorStore } from "../stores/editor";
import UiIcon from "./UiIcon.vue";

const emit = defineEmits<{ close: []; import: [] }>();

const workspace = useWorkspaceStore();
const editor = useEditorStore();
const { project, dirty, busy, canUndo, canRedo } = storeToRefs(workspace);
const { theme } = storeToRefs(editor);

const sceneName = computed(() => {
  if (!project.value) {
    return "";
  }
  const scenes = project.value.scenes ?? [];
  const selected = scenes.find((scene) => scene.id === editor.selectedSceneId);
  return (selected ?? scenes[0])?.name ?? "";
});
const themeLabel = computed(() => (theme.value === "dark" ? "Light" : "Dark"));
const themeTitle = computed(() => (theme.value === "dark" ? "Switch to light theme" : "Switch to dark theme"));
</script>

<template>
  <header class="app-header">
    <div class="brand">
      <img class="brand-logo" src="/scenekit.png" alt="" width="42" height="42" />
      <span class="brand-name">SceneKit</span>
    </div>

    <template v-if="project">
      <span class="header-sep" aria-hidden="true"></span>
      <div class="breadcrumb" aria-label="Project and scene">
        <span class="crumb-project">{{ project.name }}</span>
        <span class="crumb-sep">/</span>
        <span class="crumb-scene">{{ sceneName }}</span>
      </div>
      <div class="grow"></div>

      <div class="header-actions">
        <button
          class="icon-btn"
          type="button"
          title="Undo · Ctrl+Z"
          aria-label="Undo"
          :disabled="!canUndo || busy"
          @click="workspace.undo()"
        >
          <UiIcon name="undo" />
        </button>
        <button
          class="icon-btn"
          type="button"
          title="Redo · Ctrl+Shift+Z"
          aria-label="Redo"
          :disabled="!canRedo || busy"
          @click="workspace.redo()"
        >
          <UiIcon name="redo" />
        </button>
        <button
          class="btn btn-quiet"
          type="button"
          title="Export project JSON"
          :disabled="busy"
          @click="workspace.exportProjectJSON()"
        >
          <UiIcon name="export" /><span class="optional-label">Export</span>
        </button>
        <button class="btn btn-quiet" type="button" title="Import project JSON" :disabled="busy" @click="emit('import')">
          <UiIcon name="import" /><span class="optional-label">Import</span>
        </button>
        <button
          class="btn btn-quiet theme-toggle"
          type="button"
          :title="themeTitle"
          :aria-label="themeTitle"
          @click="editor.toggleTheme()"
        >
          <UiIcon :name="theme === 'dark' ? 'sun' : 'moon'" />{{ themeLabel }}
        </button>
        <button
          class="btn btn-primary"
          type="button"
          title="Save · Ctrl+S"
          :disabled="!dirty || busy"
          @click="workspace.save()"
        >
          Save
        </button>
        <button class="btn btn-quiet" type="button" title="Close project" @click="emit('close')">
          <UiIcon name="close" /><span class="optional-label">Close</span>
        </button>
      </div>
    </template>

    <template v-else>
      <div class="grow"></div>
      <button
        class="btn btn-quiet theme-toggle"
        type="button"
        :title="themeTitle"
        :aria-label="themeTitle"
        @click="editor.toggleTheme()"
      >
        <UiIcon :name="theme === 'dark' ? 'sun' : 'moon'" />{{ themeLabel }}
      </button>
    </template>
  </header>
</template>
