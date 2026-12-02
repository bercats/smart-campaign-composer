<script setup lang="ts">
import { pieces } from './reveal'

// Campaign text as one recipient reads it: the sample person's first name stands where the
// variable is, tinted, because it changes per person. No lang attribute and never
// text-transform (docs/PLAN.md, item 13, cut 5).
defineProps<{ text: string; name?: string }>()
</script>

<template>
  <span>
    <template v-for="(piece, i) in pieces(text, name)" :key="i">
      <span v-if="piece.name" class="name" title="First name, changes per person">{{ piece.text }}</span>
      <template v-else>{{ piece.text }}</template>
    </template>
  </span>
</template>

<style scoped>
.name {
  padding: 0 3px;
  border-bottom: 1px dashed var(--accent);
  border-radius: var(--radius-sm);
  background: var(--accent-tint);
  color: var(--accent-hover);
}
</style>
