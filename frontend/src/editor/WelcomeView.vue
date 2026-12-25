<script setup lang="ts">
import { storeToRefs } from "pinia";

import { useWorkspaceStore } from "../stores/app";
import CreateProjectForm from "./CreateProjectForm.vue";
import UiIcon from "./UiIcon.vue";

const workspace = useWorkspaceStore();
const { busy } = storeToRefs(workspace);

function onOpen(): void {
  void workspace.openProject();
}

function onImport(): void {
  void workspace.importProjectJSON();
}
</script>

<template>
  <section class="welcome">
    <div class="welcome-copy">
      <img class="welcome-logo" src="/scenekit.png" alt="" width="76" height="76" />
      <p class="eyebrow">Local authoring</p>
      <h1>Shape a branching story, scene by scene.</h1>
      <p class="lede">
        Create a project in an empty folder, open an existing <code>project.json</code>, or import a project JSON
        exchange file. Everything stays on this machine.
      </p>
    </div>
    <div class="welcome-actions">
      <CreateProjectForm :busy="busy" @submit="workspace.createProject($event)" />
      <div class="card welcome-open-card">
        <h2>Open or import</h2>
        <p>Select a <code>project.json</code> file from a SceneKit project folder, including the bundled example at <code>examples/LockedDoor/project.json</code>.</p>
        <div class="button-row">
          <button class="btn btn-secondary" type="button" :disabled="busy" @click="onOpen">
            <UiIcon name="panel" /> Open Project…
          </button>
          <button class="btn btn-quiet" type="button" :disabled="busy" @click="onImport">
            <UiIcon name="import" /> Import Project JSON…
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
