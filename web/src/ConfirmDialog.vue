<script setup lang="ts">
import { onMounted, ref } from 'vue'

// A question before something that cannot be taken back. A native <dialog>: it traps focus,
// closes on Escape and dims the page. Focus opens on the safe button.
defineProps<{ title: string; body: string; keep: string; confirm: string; danger?: boolean; busy?: boolean }>()
const emit = defineEmits<{ confirm: []; close: [] }>()

const dialog = ref<HTMLDialogElement>()
onMounted(() => dialog.value!.showModal())
</script>

<template>
  <dialog ref="dialog" aria-labelledby="dialog-title" @close="emit('close')">
    <h2 id="dialog-title">{{ title }}</h2>
    <p>{{ body }}</p>
    <div class="actions">
      <button type="button" class="btn" autofocus :disabled="busy" @click="dialog!.close()">{{ keep }}</button>
      <button type="button" class="btn" :class="danger ? 'danger' : 'primary'" :disabled="busy" :aria-busy="busy" @click="emit('confirm')">
        {{ confirm }}
      </button>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  width: calc(100% - 2 * var(--space-5));
  max-width: 480px;
  margin-top: min(200px, 20vh);
  padding: var(--space-5);
  border: 0;
  border-radius: var(--radius-lg);
  background: var(--surface);
  color: var(--ink);
  box-shadow: var(--shadow-3);
  animation: pop var(--dur-slow) var(--ease-out) backwards;
}

dialog::backdrop {
  background: var(--scrim);
  animation: fade var(--dur-slow) var(--ease-out) backwards;
}

h2 {
  font: var(--text-h2);
  letter-spacing: -0.01em;
}

p {
  margin-top: var(--space-2);
  color: var(--ink-2);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: var(--space-3);
  padding-top: var(--space-5);
}

@media (prefers-reduced-motion: reduce) {
  dialog,
  dialog::backdrop {
    animation: none;
  }
}
</style>
