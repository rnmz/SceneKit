<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";

defineProps<{
  title: string;
  message: string;
  busy: boolean;
}>();

const emit = defineEmits<{ save: []; discard: []; cancel: [] }>();

const cancelRef = ref<HTMLButtonElement | null>(null);

function onKeyDown(event: KeyboardEvent): void {
  if (event.key === "Escape") {
    event.preventDefault();
    emit("cancel");
  }
}

onMounted(() => {
  window.addEventListener("keydown", onKeyDown);
  cancelRef.value?.focus();
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKeyDown);
});
</script>

<template>
  <div class="modal-backdrop" role="presentation" @click.self="emit('cancel')">
    <div class="modal-card" role="dialog" aria-modal="true" aria-labelledby="confirm-title" aria-describedby="confirm-message">
      <h2 id="confirm-title">{{ title }}</h2>
      <p id="confirm-message">{{ message }}</p>
      <div class="modal-actions">
        <button ref="cancelRef" class="btn btn-quiet" type="button" :disabled="busy" @click="emit('cancel')">
          Cancel
        </button>
        <button class="btn btn-danger" type="button" :disabled="busy" @click="emit('discard')">Discard</button>
        <button class="btn btn-primary" type="button" :disabled="busy" @click="emit('save')">
          {{ busy ? "Saving…" : "Save" }}
        </button>
      </div>
    </div>
  </div>
</template>
