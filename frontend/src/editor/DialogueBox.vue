<script setup lang="ts">
import { computed } from "vue";

import type { DialogueStyle } from "../../bindings/scenekit/internal/project";
import {
  DIALOGUE_PADDING_X,
  DIALOGUE_PADDING_Y,
  DIALOGUE_RADIUS,
  DIALOGUE_SPEAKER_PX,
  DIALOGUE_TEXT_PX,
} from "../domain/dialogue";

const props = defineProps<{
  style: DialogueStyle;
  scale: number;
  speaker: string;
  text: string;
  skinUrl?: string | null;
  fontFamily?: string | null;
  animate?: boolean;
}>();

const boxStyle = computed(() => {
  const style: Record<string, string> = {
    padding: `${DIALOGUE_PADDING_Y * props.scale}px ${DIALOGUE_PADDING_X * props.scale}px`,
    borderRadius: `${DIALOGUE_RADIUS * props.scale}px`,
    fontSize: `${DIALOGUE_TEXT_PX * props.scale}px`,
    animationDuration: `${props.style.durationMs}ms`,
  };
  if (props.skinUrl) {
    style.backgroundImage = `url("${props.skinUrl}")`;
  }
  if (props.fontFamily) {
    style.fontFamily = `"${props.fontFamily}", "Segoe UI", sans-serif`;
  }
  return style;
});
const speakerStyle = computed(() => ({ fontSize: `${DIALOGUE_SPEAKER_PX * props.scale}px` }));
const animationClass = computed(() =>
  props.animate && props.style.entrance !== "none" ? `entrance-${props.style.entrance}` : "",
);
</script>

<template>
  <div class="dialogue-box" :class="animationClass" :style="boxStyle">
    <strong v-if="speaker" :style="speakerStyle">{{ speaker }}</strong>
    <div class="dialogue-text">{{ text }}</div>
    <span class="dialogue-advance" aria-hidden="true">▾</span>
  </div>
</template>
