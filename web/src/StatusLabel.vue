<script setup lang="ts">
import AppIcon, { type IconName } from './AppIcon.vue'
import type { Status } from './api'

// The marketer's word for each campaign status, with an icon: never colour alone.
const labels: Record<Status, [word: string, icon: IconName]> = {
  draft: ['Draft', 'draft'],
  audience_ready: ['Audience ready', 'people'],
  content_ready: ['Awaiting approval', 'clock'],
  sending: ['Sending', 'plane'],
  completed: ['Completed', 'check'],
  cancelled: ['Cancelled', 'stopped'],
}

defineProps<{ status: Status }>()
</script>

<template>
  <span class="status" :class="status">
    <AppIcon :name="labels[status][1]" :size="14" :class="{ fly: status === 'sending' }" />
    {{ labels[status][0] }}
  </span>
</template>

<style scoped>
.status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 10px 0 8px;
  border: 1px solid transparent;
  border-radius: var(--radius-pill);
  font: 600 13px/18px var(--font-sans);
  white-space: nowrap;
}

.draft {
  background: var(--status-draft-bg);
  color: var(--status-draft-text);
}

.audience_ready {
  background: var(--status-audience-ready-bg);
  color: var(--status-audience-ready-text);
}

.content_ready {
  background: var(--status-awaiting-bg);
  color: var(--status-awaiting-text);
}

.sending {
  background: var(--status-sending-bg);
  color: var(--status-sending-text);
}

.completed {
  background: var(--status-completed-bg);
  color: var(--status-completed-text);
}

.cancelled {
  border-color: var(--line-strong);
  background: var(--status-cancelled-bg);
  color: var(--status-cancelled-text);
}
</style>
