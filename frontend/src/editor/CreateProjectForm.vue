<script setup lang="ts">
import { ref } from "vue";

import type { CreateProjectRequest } from "../../bindings/scenekit/internal/application";
import {
  DEFAULT_RESOLUTION,
  validateProjectName,
  validateResolutionInput,
} from "../domain/project";

defineProps<{ busy: boolean }>();
const emit = defineEmits<{ submit: [request: CreateProjectRequest] }>();

const name = ref("");
const width = ref(String(DEFAULT_RESOLUTION.width));
const height = ref(String(DEFAULT_RESOLUTION.height));
const localError = ref<string | null>(null);

function submit(): void {
  const nameMessage = validateProjectName(name.value);
  if (nameMessage) {
    localError.value = nameMessage;
    return;
  }
  if (width.value.trim() === "" || height.value.trim() === "") {
    localError.value = "Canvas width and height are required.";
    return;
  }
  const parsedWidth = Number(width.value);
  const parsedHeight = Number(height.value);
  const resolutionMessage = validateResolutionInput(parsedWidth, parsedHeight);
  if (resolutionMessage) {
    localError.value = resolutionMessage;
    return;
  }
  localError.value = null;
  emit("submit", {
    name: name.value.trim(),
    resolution: { width: parsedWidth, height: parsedHeight },
  });
}
</script>

<template>
  <form class="card create-card" @submit.prevent="submit">
    <h2>Create a new project</h2>
    <div class="field">
      <label for="project-name">Project name</label>
      <input
        id="project-name"
        v-model="name"
        type="text"
        maxlength="120"
        placeholder="Locked Door"
        autocomplete="off"
        :disabled="busy"
      />
    </div>
    <div class="field-row">
      <div class="field">
        <label for="canvas-width">Canvas width</label>
        <input
          id="canvas-width"
          v-model="width"
          type="number"
          min="1"
          max="16384"
          step="1"
          inputmode="numeric"
          :disabled="busy"
        />
      </div>
      <div class="field">
        <label for="canvas-height">Canvas height</label>
        <input
          id="canvas-height"
          v-model="height"
          type="number"
          min="1"
          max="16384"
          step="1"
          inputmode="numeric"
          :disabled="busy"
        />
      </div>
    </div>
    <p v-if="localError" class="field-error" role="alert">{{ localError }}</p>
    <p class="hint">Next, choose an empty folder for <code>project.json</code>.</p>
    <button class="btn btn-primary" type="submit" :disabled="busy">
      {{ busy ? "Working…" : "Choose Folder & Create" }}
    </button>
  </form>
</template>
