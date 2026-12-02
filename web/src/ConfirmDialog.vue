<script setup lang="ts">
import { onMounted, ref } from 'vue'

// A question before something that cannot be taken back. A native <dialog>: it traps focus,
// closes on Escape and dims the page. Focus opens on the safe button. The approval fills the
// two slots: more than a sentence to say, and a button whose words change.
const props = defineProps<{ title: string; body?: string; keep: string; confirm?: string; danger?: boolean; busy?: boolean; disabled?: boolean; wide?: boolean }>()
const emit = defineEmits<{ confirm: []; close: [] }>()

const dialog = ref<HTMLDialogElement>()
onMounted(() => dialog.value!.showModal())

// While it is busy it cannot be closed: the answer to what it started must find it open. A
// browser lets a page refuse Escape once and closes the dialog on the second press, so one
// that closed while busy opens again. Seen with two real presses during an approval: the page
// stayed on "Awaiting approval" while the campaign was sending.
function closed() {
  if (props.busy) dialog.value!.showModal()
  else emit('close')
}
</script>

<template>
  <dialog ref="dialog" :class="{ wide }" aria-labelledby="dialog-title" @cancel="busy && $event.preventDefault()" @close="closed">
    <h2 id="dialog-title">{{ title }}</h2>
    <slot>
      <p>{{ body }}</p>
    </slot>
    <div class="actions">
      <button type="button" class="btn" autofocus :disabled="busy" @click="dialog!.close()">{{ keep }}</button>
      <button type="button" class="btn" :class="danger ? 'danger' : 'primary'" :disabled="busy || disabled" :aria-busy="busy" @click="emit('confirm')">
        <slot name="confirm">{{ confirm }}</slot>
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

/* P1 to P6 are wider than A11 and M15, and stand higher. */
dialog.wide {
  max-width: 540px;
  margin-top: min(160px, 16vh);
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
