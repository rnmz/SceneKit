<script setup lang="ts">
import type { ErrorInfo } from "../../bindings/scenekit/internal/application";

defineProps<{ error: ErrorInfo }>();
const emit = defineEmits<{ dismiss: []; reload: []; export: [] }>();
</script>

<template>
  <div class="error-banner" role="alert">
    <div class="error-banner-body">
      <span class="error-code">{{ error.code }}</span>
      <span class="error-message">{{ error.message }}</span>
      <span v-if="error.fieldPath" class="error-meta">Field: <code>{{ error.fieldPath }}</code></span>
      <span v-if="error.entityId" class="error-meta">Entity: <code>{{ error.entityId }}</code></span>
    </div>
    <div class="error-actions">
      <template v-if="error.code === 'CONFLICT'">
        <button class="btn btn-quiet" type="button" @click="emit('reload')">Reload from disk</button>
        <button class="btn btn-quiet" type="button" @click="emit('export')">Export to new location</button>
      </template>
      <button class="btn btn-ghost" type="button" @click="emit('dismiss')">Dismiss</button>
    </div>
  </div>
</template>
