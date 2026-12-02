<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from './AppIcon.vue'
import type { Length, Problem } from './api'
import { num } from './format'

// A text's length next to its limit, in the server's numbers: the page never counts. Under it,
// what the server says is wrong with the text, in its own words.
const props = defineProps<{
  label: string
  length?: Length // not known yet: the row is empty and keeps its height
  waiting?: boolean // the server is counting an edit: the number dims and stays
  problems?: Problem[]
}>()

const over = computed(() => !!props.length && props.length.length > props.length.limit)
</script>

<template>
  <div class="counter tabular" :class="{ counted: length }">
    <template v-if="length">
      <span class="label">{{ label }}</span>
      <span class="meter" aria-hidden="true">
        <span :class="{ over }" :style="{ width: Math.min(100, (100 * length.length) / length.limit) + '%' }"></span>
      </span>
      <span class="number" :class="{ over, waiting }">{{ num(length.length) }} / {{ num(length.limit) }}</span>
      <AppIcon v-if="over" name="alert" class="bad" />
      <AppIcon v-else name="check" :weight="2.5" class="draw" />
      <span class="sr">{{ over ? 'Too long' : 'Fits' }}</span>
    </template>
    <span v-for="problem in problems" :key="problem.message" class="problem">{{ problem.message }}</span>
  </div>
</template>

<style scoped>
.counter {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-1) 10px;
  min-height: 28px;
  font: var(--text-small);
}

/* The counters fade in when the check has passed, and the tick draws itself after them. */
.counted {
  animation: fade var(--dur-base) var(--ease-out) backwards;
}

.label {
  color: var(--ink-2);
}

.meter {
  display: block;
  width: 64px;
  height: 6px;
  overflow: hidden;
  border-radius: var(--radius-pill);
  background: var(--track);
}

.meter span {
  display: block;
  height: 100%;
  background: var(--ink-2);
}

.meter .over {
  background: var(--delivery-failed-hatch);
}

.number {
  font-weight: 600;
  transition: color var(--dur-fast) var(--ease-out);
}

.number.over,
.bad,
.problem {
  color: var(--danger);
}

.number.waiting {
  color: var(--ink-3);
}

.draw {
  color: var(--success);
}

.draw :deep(path) {
  stroke-dasharray: 20;
  animation: draw var(--dur-slow) var(--ease-out) var(--dur-base) backwards;
}

@keyframes draw {
  from {
    stroke-dashoffset: 20;
  }
}

.problem {
  flex: 1 1 100%;
}

@media (prefers-reduced-motion: reduce) {
  .counted,
  .draw :deep(path) {
    animation: none;
  }
}
</style>
