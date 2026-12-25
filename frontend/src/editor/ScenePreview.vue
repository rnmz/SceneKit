<script setup lang="ts">
import { computed } from "vue";

import type { Resolution, Scene } from "../../bindings/scenekit/internal/project";
import SceneElementView from "./SceneElementView.vue";

const props = defineProps<{
  scene: Scene;
  resolution: Resolution;
  assetHandles: Record<string, string>;
  width?: number;
}>();

const width = computed(() => props.width ?? 58);
const scale = computed(() => width.value / props.resolution.width);
const height = computed(() => props.resolution.height * scale.value);
const elements = computed(() => (props.scene.elements ?? []).filter((element) => element.visible));

function assetUrlFor(element: { props?: Record<string, unknown> | null }): string | null {
  const assetId = element.props?.assetId;
  return typeof assetId === "string" && assetId ? props.assetHandles[assetId] ?? null : null;
}
</script>

<template>
  <div class="scene-preview" :style="{ width: `${width}px`, height: `${height}px` }" aria-hidden="true">
    <div
      class="scene-preview-stage"
      :style="{ width: `${resolution.width}px`, height: `${resolution.height}px`, transform: `scale(${scale})` }"
    >
      <SceneElementView
        v-for="element in elements"
        :key="element.id"
        :element="element"
        :scale="1"
        :asset-url="assetUrlFor(element)"
        :asset-missing="Boolean(element.props?.assetId) && !assetUrlFor(element)"
      />
    </div>
  </div>
</template>
