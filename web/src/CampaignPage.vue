<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import {
  type Campaign,
  type Content,
  type Snapshot,
  approve,
  deriveAudience,
  eventsURL,
  generateContent,
  getCampaign,
} from './api'

const props = defineProps<{ id: string }>()

const campaign = ref<Campaign>()
const snapshot = ref<Snapshot>()
const draft = reactive<Content>({ sms: '', email_subject: '', email_body: '' })
const busy = ref(false)
const error = ref('')
let events: EventSource | undefined

// The step shown is the campaign's status on the server, so a refresh restores it.
const status = computed(() => snapshot.value?.status ?? campaign.value?.status)
const content = computed(() => campaign.value?.content ?? (draft.sms ? draft : null))

async function load() {
  campaign.value = await getCampaign(props.id)
  if (campaign.value.status === 'sending' || campaign.value.status === 'completed') follow()
}

function follow() {
  events?.close()
  events = new EventSource(eventsURL(props.id))
  events.onmessage = (e) => {
    snapshot.value = JSON.parse(e.data)
    if (snapshot.value?.status === 'completed') events?.close()
  }
}

// Every action goes through run: one at a time, errors shown, and the campaign reloaded afterwards.
async function run(action?: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action?.()
  } catch (e) {
    error.value = String(e)
  }
  try {
    await load()
  } catch (e) {
    error.value = String(e)
  }
  busy.value = false
}

async function generate() {
  Object.assign(draft, { sms: '', email_subject: '', email_body: '' })
  for await (const event of generateContent(props.id)) {
    if (event.type === 'failed') throw new Error(event.error)
    draft[event.field] += event.text
  }
}

// pageshow, not onMounted: it also fires when Back restores this page from the browser's memory.
addEventListener('pageshow', () => run())
</script>

<template>
  <p><a href="/">All campaigns</a></p>
  <p v-if="error" role="alert">{{ error }}</p>

  <template v-if="campaign">
    <h1>Campaign #{{ campaign.id }}</h1>
    <p>Brief: {{ campaign.brief }}</p>
    <p>Status: {{ status }}</p>
    <p v-if="campaign.audience_count !== null">Audience: {{ campaign.audience_count }} users</p>

    <dl v-if="content">
      <dt>SMS</dt>
      <dd>{{ content.sms }}</dd>
      <dt>Email subject</dt>
      <dd>{{ content.email_subject }}</dd>
      <dt>Email body</dt>
      <dd style="white-space: pre-wrap">{{ content.email_body }}</dd>
    </dl>

    <button v-if="status === 'draft'" :disabled="busy" @click="run(() => deriveAudience(id))">Derive audience</button>
    <button v-else-if="status === 'audience_ready'" :disabled="busy" @click="run(generate)">Generate content</button>
    <button v-else-if="status === 'content_ready'" :disabled="busy" @click="run(() => approve(id))">
      Approve and send
    </button>

    <table v-else-if="snapshot">
      <thead>
        <tr>
          <th>Channel</th>
          <th>Pending</th>
          <th>Sent</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(counts, channel) in snapshot.counts" :key="channel">
          <td>{{ channel }}</td>
          <td>{{ counts.pending ?? 0 }}</td>
          <td>{{ counts.sent ?? 0 }}</td>
        </tr>
      </tbody>
    </table>
  </template>
</template>
