<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ApiError, type Campaign, type Snapshot, approve, followDelivery } from './api'

// The skeleton's bare steps for the approval and the delivery, kept inside the new shell so
// that the whole flow still completes. Item 16 replaces them; nothing here is the handoff's design.
const campaign = defineModel<Campaign>({ required: true })

const id = String(campaign.value.id)
const snapshot = ref<Snapshot>()
const busy = ref(false)
const error = ref('')
let unfollow = () => {}

// Waiting and sent per channel, from the contract's snapshot or, until item 12, the skeleton's.
const rows = computed(() => {
  const s = snapshot.value
  if (s?.delivery) return Object.entries(s.delivery.channels).map(([channel, c]) => [channel, c.pending + c.sending + c.retry, c.sent])
  return Object.entries(s?.counts ?? {}).map(([channel, c]) => [channel, c.pending ?? 0, c.sent ?? 0])
})

function follow() {
  unfollow()
  unfollow = followDelivery(id, (s) => {
    snapshot.value = s
    campaign.value = { ...campaign.value, status: s.status }
  })
}

async function send() {
  busy.value = true
  error.value = ''
  try {
    campaign.value = await approve(id, campaign.value.content_version)
    follow()
  } catch (e) {
    if (e instanceof ApiError && e.campaign) campaign.value = e.campaign // a 409 carries the current state
    error.value = e instanceof Error ? e.message : String(e)
  }
  busy.value = false
}

onMounted(() => {
  if (campaign.value.status === 'sending' || campaign.value.status === 'completed') follow()
})
onBeforeUnmount(() => unfollow())
</script>

<template>
  <p v-if="error" role="alert">{{ error }}</p>

  <p v-if="campaign.status === 'content_ready'">
    <button type="button" class="btn primary" :disabled="busy" @click="send">Approve and send</button>
  </p>

  <table v-else-if="rows.length">
    <thead>
      <tr>
        <th>Channel</th>
        <th>Waiting</th>
        <th>Sent</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="[channel, waiting, sent] in rows" :key="channel">
        <td>{{ channel }}</td>
        <td>{{ waiting }}</td>
        <td>{{ sent }}</td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
th,
td {
  padding: var(--space-1) var(--space-5) var(--space-1) 0;
  text-align: left;
}
</style>
