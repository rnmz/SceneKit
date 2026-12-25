<script setup lang="ts">
import { computed, ref } from "vue";
import { storeToRefs } from "pinia";

import { useWorkspaceStore } from "./stores/app";
import { useEditorStore } from "./stores/editor";
import AppHeader from "./editor/AppHeader.vue";
import ConfirmDialog from "./editor/ConfirmDialog.vue";
import DiagnosticsDrawer from "./editor/DiagnosticsDrawer.vue";
import ErrorBanner from "./editor/ErrorBanner.vue";
import StudioWorkspace from "./editor/StudioWorkspace.vue";
import UiIcon from "./editor/UiIcon.vue";
import WelcomeView from "./editor/WelcomeView.vue";

type PendingAction = "close" | "import";

const workspace = useWorkspaceStore();
const editor = useEditorStore();
const {
  project,
  dirty,
  busy,
  error,
  diagnostics,
  diagnosticsMode,
  savedAt,
  lastMessage,
  importMissing,
  missingAssetNames,
} = storeToRefs(workspace);
const { diagnosticsOpen } = storeToRefs(editor);

const pendingAction = ref<PendingAction | null>(null);

const pendingTitle = computed(() => (pendingAction.value === "close" ? "Unsaved changes" : "Open another project"));
const pendingMessage = computed(() =>
  pendingAction.value === "close"
    ? "This project has unsaved changes. Save them, discard them, or cancel to keep working."
    : "This project has unsaved changes. Save them, discard them, or cancel before importing another project.",
);
const statusText = computed(() => {
  if (busy.value) {
    return "Working…";
  }
  if (dirty.value) {
    return "Unsaved changes";
  }
  if (lastMessage.value) {
    return lastMessage.value;
  }
  if (project.value) {
    return savedAt.value ? "Saved" : "Saved";
  }
  return "No project open";
});

async function runPendingAction(action: PendingAction): Promise<void> {
  if (action === "close") {
    await workspace.close();
  } else {
    await workspace.importProjectJSON();
  }
}

function requestClose(): void {
  if (dirty.value) {
    pendingAction.value = "close";
    return;
  }
  void workspace.close();
}

function requestImport(): void {
  if (dirty.value) {
    pendingAction.value = "import";
    return;
  }
  void workspace.importProjectJSON();
}

async function confirmSave(): Promise<void> {
  const action = pendingAction.value;
  if (!action) {
    return;
  }
  const saved = await workspace.save();
  if (saved) {
    pendingAction.value = null;
    await runPendingAction(action);
  }
}

async function confirmDiscard(): Promise<void> {
  const action = pendingAction.value;
  pendingAction.value = null;
  if (action) {
    await runPendingAction(action);
  }
}

function cancelPending(): void {
  pendingAction.value = null;
}
</script>

<template>
  <div class="app-shell">
    <AppHeader @close="requestClose" @import="requestImport" />

    <ErrorBanner
      v-if="error"
      :error="error"
      @dismiss="workspace.dismissError()"
      @reload="workspace.reloadProject()"
      @export="workspace.exportProjectJSON()"
    />

    <div v-if="importMissing.length" class="notice-banner" role="status">
      <div class="notice-body">
        <strong>Imported with missing media:</strong>
        <code v-for="path in importMissing" :key="path">{{ path }}</code>
      </div>
      <button class="btn btn-ghost" type="button" @click="workspace.dismissImportMissing()">Dismiss</button>
    </div>

    <div v-if="missingAssetNames.length" class="notice-banner warning" role="status">
      <div class="notice-body">
        <UiIcon name="warning" />
        <span>Missing media files: {{ missingAssetNames.join(", ") }}. Select the layer and use Relink in the inspector.</span>
      </div>
    </div>

    <main class="app-main">
      <StudioWorkspace v-if="project" />
      <WelcomeView v-else />
    </main>

    <DiagnosticsDrawer
      v-if="project"
      v-model:open="diagnosticsOpen"
      :diagnostics="diagnostics"
      :mode="diagnosticsMode"
    />

    <footer class="status-bar">
      <span class="status-left">
        <span class="status-dot" :class="{ dirty }" aria-hidden="true"></span>
        {{ statusText }}
      </span>
      <span class="status-right">
        <template v-if="project">{{ project.resolution.width }} × {{ project.resolution.height }}</template>
        <span v-if="project" class="status-sep" aria-hidden="true"></span>
        <span>SceneKit</span>
      </span>
    </footer>

    <ConfirmDialog
      v-if="pendingAction"
      :title="pendingTitle"
      :message="pendingMessage"
      :busy="busy"
      @save="confirmSave"
      @discard="confirmDiscard"
      @cancel="cancelPending"
    />
  </div>
</template>
