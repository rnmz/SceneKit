<script setup lang="ts">
import { computed } from "vue";

import type { Element } from "../../bindings/scenekit/internal/project";
import UiIcon from "./UiIcon.vue";

const props = defineProps<{
  element: Element;
  scale: number;
  assetUrl?: string | null;
  assetMissing?: boolean;
}>();

const geometryStyle = computed(() => ({
  left: `${props.element.x * props.scale}px`,
  top: `${props.element.y * props.scale}px`,
  width: `${props.element.width * props.scale}px`,
  height: `${props.element.height * props.scale}px`,
  opacity: props.element.opacity,
}));
const data = computed<Record<string, unknown>>(() => props.element.props ?? {});
const textStyle = computed(() => ({
  fontSize: `${Number(data.value.fontSize ?? 48) * props.scale}px`,
  color: String(data.value.color ?? "#302923"),
}));
const buttonStyle = computed(() => ({
  background: String(data.value.background ?? "#BD5336"),
  color: String(data.value.color ?? "#FFFFFF"),
  borderRadius: `${8 * props.scale}px`,
  fontSize: `${24 * props.scale}px`,
}));
const panelStyle = computed(() => ({
  background: String(data.value.background ?? "#F6F2EC"),
  borderRadius: `${12 * props.scale}px`,
}));
const imageStyle = computed(() => ({
  objectFit: (data.value.fit as "contain" | "cover" | "fill" | undefined) ?? "contain",
}));
const missingLabel = computed(() => (props.assetMissing ? "Missing image" : "Image not assigned"));
</script>

<template>
  <div
    class="scene-element"
    :class="{ locked: element.locked }"
    :style="geometryStyle"
    :data-element-id="element.id"
  >
    <div v-if="element.kind === 'text'" class="el-text" :style="textStyle">{{ data.text }}</div>
    <img
      v-else-if="element.kind === 'image' && assetUrl"
      class="el-image"
      :src="assetUrl"
      :alt="element.name"
      :style="imageStyle"
      draggable="false"
    />
    <div
      v-else-if="element.kind === 'image'"
      class="el-missing"
      :style="{ fontSize: `${Math.max(10, 16 * scale)}px`, borderRadius: `${8 * scale}px`, gap: `${4 * scale}px` }"
    >
      <UiIcon name="image" :size="Math.max(12, 22 * scale)" />
      <span>{{ missingLabel }}</span>
    </div>
    <div v-else-if="element.kind === 'button'" class="el-button" :style="buttonStyle">{{ data.label }}</div>
    <div v-else class="el-panel" :style="panelStyle"></div>
  </div>
</template>
