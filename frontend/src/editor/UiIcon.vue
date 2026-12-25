<script setup lang="ts">
import { computed } from "vue";

import { ICON_PATHS, type IconName } from "./icons";

const props = defineProps<{ name: IconName; size?: number }>();
const d = computed(() => ICON_PATHS[props.name]);
</script>

<template>
  <svg
    class="ui-icon"
    :width="size ?? 16"
    :height="size ?? 16"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.7"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    focusable="false"
  >
    <path :d="d" />
  </svg>
</template>
