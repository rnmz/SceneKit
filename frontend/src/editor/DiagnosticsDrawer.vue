<script setup lang="ts">
import { computed } from "vue";

import type { Diagnostic } from "../../bindings/scenekit/internal/project";
import { countDiagnostics } from "../domain/project";

const props = defineProps<{
  diagnostics: Diagnostic[];
  mode: "draft" | "play";
  open: boolean;
}>();

const emit = defineEmits<{ "update:open": [value: boolean] }>();

const counts = computed(() => countDiagnostics(props.diagnostics));
</script>

<template>
  <section class="drawer" aria-label="Diagnostics">
    <button
      class="drawer-toggle"
      type="button"
      :aria-expanded="open"
      aria-controls="diagnostics-list"
      @click="emit('update:open', !open)"
    >
      <span class="drawer-title">Diagnostics</span>
      <span class="drawer-mode">{{ mode === "play" ? "Play check" : "Draft check" }}</span>
      <span v-if="counts.errors" class="count count-error">
        {{ counts.errors }} error{{ counts.errors === 1 ? "" : "s" }}
      </span>
      <span v-if="counts.warnings" class="count count-warning">
        {{ counts.warnings }} warning{{ counts.warnings === 1 ? "" : "s" }}
      </span>
      <span class="drawer-chevron" aria-hidden="true">{{ open ? "▾" : "▸" }}</span>
    </button>
    <ul v-if="open" id="diagnostics-list" class="diagnostic-list">
      <li v-if="diagnostics.length === 0" class="diagnostic-empty">No problems found.</li>
      <li
        v-for="(diagnostic, index) in diagnostics"
        :key="`${diagnostic.code}-${diagnostic.entityId ?? ''}-${diagnostic.fieldPath ?? ''}-${index}`"
        class="diagnostic-item"
        :class="`severity-${diagnostic.severity}`"
      >
        <span class="severity-badge">{{ diagnostic.severity }}</span>
        <span class="diagnostic-message">{{ diagnostic.message }}</span>
        <span class="diagnostic-meta">
          <code>{{ diagnostic.code }}</code>
          <template v-if="diagnostic.entityId"> · {{ diagnostic.entityId }}</template>
          <template v-if="diagnostic.fieldPath"> · {{ diagnostic.fieldPath }}</template>
        </span>
      </li>
    </ul>
  </section>
</template>
