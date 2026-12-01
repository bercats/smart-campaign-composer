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
const progress = ref('') // why the last attempt was refused, while the next one runs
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

// The streamed text is a draft until the validated event. After a failure the last draft stays on screen.
async function generate() {
  progress.value = ''
  for await (const event of generateContent(props.id, campaign.value!.content_version)) {
    if (event.type === 'attempt') Object.assign(draft, { sms: '', email_subject: '', email_body: '' })
    else if (event.type === 'delta') draft[event.field] += event.text
    else if (event.type === 'invalid')
      progress.value = `${event.problems.map((p) => p.message).join(' ')} Claude is rewriting it. Attempt ${event.attempt + 1} of 3.`
    else if (event.type === 'failed') throw new Error([event.message, ...event.problems.map((p) => p.message)].join(' '))
  }
  progress.value = ''
}

// pageshow, not onMounted: it also fires when Back restores this page from the browser's memory.
addEventListener('pageshow', async () => {
  await run()
  // The home page comes here even when its derivation failed, and leaves the reason behind.
  error.value ||= sessionStorage.getItem('deriveError') ?? ''
  sessionStorage.removeItem('deriveError')
})
</script>

<template>
  <p><a href="/">All campaigns</a></p>
  <p v-if="error" role="alert">{{ error }}</p>

  <template v-if="campaign">
    <h1>Campaign #{{ campaign.id }}</h1>
    <p>Brief: {{ campaign.brief }}</p>
    <p>Status: {{ status }}</p>
    <template v-if="campaign.rule && campaign.audience">
      <p v-if="!campaign.rule.conditions.length">
        No one matches: no user in the database fits {{ campaign.rule.unmapped.map((part) => `"${part}"`).join(', ') }}.
      </p>
      <template v-else>
        <p>People who:</p>
        <ul>
          <li v-for="(condition, i) in campaign.rule.conditions" :key="i">{{ condition.text }}</li>
        </ul>
        <p v-if="campaign.rule.unmapped.length">
          Not applied: {{ campaign.rule.unmapped.map((part) => `"${part}"`).join(', ') }}. This part of your brief couldn't be turned
          into a rule, so the audience is wider than it describes.
        </p>
      </template>
      <p>
        Audience: {{ campaign.audience.matched }} matched. SMS reaches {{ campaign.audience.sms.reachable }} ({{
          campaign.audience.sms.no_consent
        }}
        without consent), email reaches {{ campaign.audience.email.reachable }} ({{ campaign.audience.email.no_consent }}
        without consent).
      </p>
      <p v-if="campaign.audience.sample.length">
        For example: {{ campaign.audience.sample.map((person) => `${person.first_name} (${person.city})`).join(', ') }}
      </p>
    </template>

    <p v-if="progress" role="status">{{ progress }}</p>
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
    <button v-else-if="status === 'content_ready'" :disabled="busy" @click="run(() => approve(id, campaign!.content_version))">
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
