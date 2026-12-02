<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import DropMenu from './DropMenu.vue'
import type { Health } from './api'

// Shown while the app runs without a Claude key. On Home it offers the demo's ready-made briefs,
// each of which shows one state; the page never needs to know how a brief triggers it.
defineProps<{ scenarios: Health['scenarios'] }>()
defineEmits<{ pick: [brief: string] }>()
</script>

<template>
  <div class="banner" role="status">
    <div class="column">
      <div class="text">
        <AppIcon name="info" :size="18" />
        <span><strong>Demo mode:</strong> no Claude API key is set, so replies are canned.</span>
      </div>
      <DropMenu v-if="scenarios.length" class="btn small" label="Try a scenario" :width="300">
        <template #button>Try a scenario <AppIcon name="down" /></template>
        <button v-for="s in scenarios" :key="s.label" type="button" role="menuitem" class="item" @click="$emit('pick', s.brief)">
          {{ s.label }}
        </button>
      </DropMenu>
    </div>
  </div>
</template>

<style scoped>
.banner {
  border-bottom: 1px solid var(--warning-line);
  background: var(--warning-tint);
}

.column {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2) var(--space-4);
  min-height: 52px;
  padding-block: var(--space-2);
}

.text {
  flex: 1 1 320px;
  display: flex;
  align-items: center;
  gap: 10px;
  font: var(--text-small);
}

.text svg {
  color: var(--warning);
}
</style>
