<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ApiError, type Campaign, type Content, type Snapshot, approve, followDelivery, generateContent } from './api'

// The skeleton's bare steps for the messages, the approval and the delivery, kept inside the
// new shell so that the whole flow still completes. Item 15 replaces the messages and item 16
// the approval and the delivery; nothing here is the handoff's design.
const props = defineProps<{ start: boolean }>() // "Write the messages" was pressed on the Audience step
const campaign = defineModel<Campaign>({ required: true })
const streaming = defineModel<boolean>('streaming', { required: true }) // this tab's generation is running

const id = String(campaign.value.id)
const snapshot = ref<Snapshot>()
const draft = reactive<Content>({ sms: '', email_subject: '', email_body: '' })
const busy = ref(false)
const error = ref('')
const progress = ref('') // why the last attempt was refused, while the next one runs
let unfollow = () => {}

const content = computed(() => campaign.value.content ?? (draft.sms ? draft : null))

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

// Every action goes through run: one at a time, with its error shown.
async function run(action: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action()
  } catch (e) {
    if (e instanceof ApiError && e.campaign) campaign.value = e.campaign // a 409 carries the current state
    error.value = e instanceof Error ? e.message : String(e)
  }
  busy.value = false
}

// The streamed text is a draft until the validated event. After a failure the last draft stays on screen.
async function generate() {
  progress.value = ''
  streaming.value = true
  let final = false
  try {
    for await (const event of generateContent(id, campaign.value.content_version)) {
      if (event.type === 'attempt') Object.assign(draft, { sms: '', email_subject: '', email_body: '' })
      else if (event.type === 'delta') draft[event.field] += event.text
      else if (event.type === 'invalid')
        progress.value = `${event.problems.map((p) => p.message).join(' ')} Claude is rewriting it. Attempt ${event.attempt + 1} of 3.`
      else if (event.type === 'validated') {
        final = true
        campaign.value = event.campaign
      } else {
        final = true
        if (event.campaign) campaign.value = event.campaign
        throw new Error([event.message, ...event.problems.map((p) => p.message)].join(' '))
      }
    }
    if (!final) throw new Error('The connection dropped while writing. Nothing was saved.')
  } finally {
    streaming.value = false
    progress.value = ''
  }
}

async function send() {
  campaign.value = await approve(id, campaign.value.content_version)
  follow()
}

onMounted(() => {
  if (props.start) run(generate)
  else if (campaign.value.status === 'sending' || campaign.value.status === 'completed') follow()
})
onBeforeUnmount(() => unfollow())
</script>

<template>
  <p v-if="error" role="alert">{{ error }}</p>
  <p v-if="progress" role="status">{{ progress }}</p>

  <dl v-if="content">
    <dt>SMS</dt>
    <dd>{{ content.sms }}</dd>
    <dt>Email subject</dt>
    <dd>{{ content.email_subject }}</dd>
    <dt>Email body</dt>
    <dd>{{ content.email_body }}</dd>
  </dl>

  <p v-if="campaign.status === 'audience_ready'">
    <button type="button" class="btn" :disabled="busy" @click="run(generate)">Generate content</button>
  </p>
  <p v-else-if="campaign.status === 'content_ready'">
    <button type="button" class="btn primary" :disabled="busy" @click="run(send)">Approve and send</button>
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
dt {
  color: var(--ink-2);
  font: var(--text-caption);
}

dd {
  margin: 0 0 var(--space-3);
  white-space: pre-wrap;
}

th,
td {
  padding: var(--space-1) var(--space-5) var(--space-1) 0;
  text-align: left;
}
</style>
