<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'

// A button that opens a short list of actions: the campaign's "⋯" and the banner's "Try a scenario".
// The items are the slot's buttons, with role="menuitem" and class "item". Choosing one, pressing
// Escape or pressing anywhere else closes it.
// shortcut: Tab moves between the items, not the arrow keys; add roving focus when a menu holds more than a handful.
defineProps<{ label: string; width: number }>() // the menu's name, and its width in pixels
defineOptions({ inheritAttrs: false }) // class and the like go to the button, not the wrapper

const open = ref(false)
const root = ref<HTMLElement>()
const button = ref<HTMLButtonElement>()

const outside = (e: Event) => {
  if (!root.value?.contains(e.target as Node)) open.value = false
}
watch(open, (isOpen) => document[isOpen ? 'addEventListener' : 'removeEventListener']('pointerdown', outside))
onBeforeUnmount(() => document.removeEventListener('pointerdown', outside))

// Focus goes back to the button, so a dialog that an item opens returns it there when it closes.
function close() {
  open.value = false
  button.value?.focus()
}
</script>

<template>
  <div ref="root" class="menu" @keydown.esc="close">
    <button
      ref="button"
      type="button"
      v-bind="$attrs"
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-label="label"
      @click="open = !open"
    >
      <slot name="button" />
    </button>
    <div v-if="open" class="list rise" role="menu" :aria-label="label" :style="{ width: `${width}px` }" @click="close">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.menu {
  position: relative;
  flex: none;
}

.list {
  position: absolute;
  right: 0;
  top: calc(100% + 6px);
  z-index: 10;
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-width: 90vw;
  padding: 6px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-2);
}

.list :slotted(.item) {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 44px;
  padding: 0 var(--space-3);
  border: 0;
  border-radius: var(--radius-item);
  background: transparent;
  color: var(--ink);
  font: var(--text-body);
  text-align: left;
  cursor: pointer;
}

.list :slotted(.item:hover),
.list :slotted(.item:focus-visible) {
  background: var(--bg);
}
</style>
