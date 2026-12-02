<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ApiError, type Campaign, approve, followDelivery } from './api'

// The skeleton's bare steps for the approval and the delivery, kept inside the new shell so
// that the whole flow still completes. Item 16 replaces them; nothing here is the handoff's design.
const campaign = defineModel<Campaign>({ required: true })

const id = String(campaign.value.id)
const busy = ref(false)
const error = ref('')
let unfollow = () => {}

// The contract's words for the counts: pending and sending are Waiting, retry is Retrying.
const rows = computed(() => {
  const channels = campaign.value.delivery?.channels
  if (!channels) return []
  return (['sms', 'email'] as const).map((channel) => {
    const c = channels[channel]
    return [channel, c.pending + c.sending, c.retry, c.sent, c.failed, c.skipped]
  })
})

// A snapshot is three fields of the campaign, so it merges into it. Only a sending campaign
// has a stream to follow: a completed one already carries its delivery.
function follow() {
  unfollow()
  unfollow = followDelivery(id, (snapshot) => (campaign.value = { ...campaign.value, ...snapshot }))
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
  if (campaign.value.status === 'sending') follow()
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
        <th>Retrying</th>
        <th>Sent</th>
        <th>Failed</th>
        <th>Skipped</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="[channel, ...counts] in rows" :key="channel">
        <td>{{ channel }}</td>
        <td v-for="(n, i) in counts" :key="i">{{ n }}</td>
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
