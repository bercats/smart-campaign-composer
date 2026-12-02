<script setup lang="ts">
import AppIcon from './AppIcon.vue'

// The warning about parts of the brief that became no condition (A3, P3). The sentence is
// about parts the audience leaves out, so it is not for a rule without conditions.
defineProps<{ parts: string[] }>()
</script>

<template>
  <div class="notice warning" role="note">
    <AppIcon name="alert" :size="18" />
    <span>
      <strong>Not applied: {{ parts.map((part) => `"${part}"`).join(', ') }}.</strong>
      {{ parts.length === 1 ? 'This part of your brief' : 'These parts of your brief' }} couldn't be turned into a rule, so the audience is wider
      than {{ parts.length === 1 ? 'it describes' : 'they describe' }}.
    </span>
  </div>
</template>
