<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import type { ApiError, Campaign } from './api'
import { num } from './format'

// The Audience step: how many people, who they are, and how many each channel can reach.
const props = defineProps<{
  campaign: Campaign
  deriving: boolean // the brief is being read
  error?: ApiError // why the last reading failed
  editing: boolean // the brief is open in the context strip
}>()
defineEmits<{ write: []; edit: []; retry: [] }>()

const rule = computed(() => props.campaign.rule)
const audience = computed(() => props.campaign.audience)
const matched = computed(() => audience.value?.matched ?? 0)
const reachable = computed(() => (audience.value ? audience.value.sms.reachable + audience.value.email.reachable : 0))
const readOnly = computed(() => props.campaign.status === 'cancelled')
const quoted = computed(() => rule.value?.unmapped.map((part) => `"${part}"`).join(', '))
const channels = computed(() => [
  { name: 'SMS', icon: 'sms' as const, reach: audience.value!.sms },
  { name: 'Email', icon: 'email' as const, reach: audience.value!.email },
])

// The headline counts up once, when an audience arrives. A recount while it is on screen
// changes the number at once, and so does everything under reduced motion (the token is 0ms).
// The number that comes back after a reading that failed is not counted again.
const shown = ref(0)
watch(
  () => (props.deriving ? undefined : audience.value?.matched),
  (to, from) => {
    if (to === undefined) return
    // The token is written 600ms, and the build's minifier turns that into .6s.
    const token = getComputedStyle(document.documentElement).getPropertyValue('--dur-count').trim()
    const duration = parseFloat(token) * (token.endsWith('ms') ? 1 : 1000)
    if (from !== undefined || !duration || shown.value === to) return void (shown.value = to)
    const start = performance.now()
    const tick = (now: number) => {
      if (audience.value?.matched !== to) return
      const t = Math.min(1, (now - start) / duration)
      shown.value = Math.round(to * (1 - (1 - t) ** 3))
      if (t < 1) requestAnimationFrame(tick)
    }
    tick(start)
  },
  { immediate: true },
)
</script>

<template>
  <!-- A1 -->
  <template v-if="deriving">
    <div class="reading" role="status"><AppIcon name="spinner" :size="18" class="spin" /> Reading your brief…</div>
    <div class="stack" aria-hidden="true">
      <div class="top">
        <div class="who">
          <span class="sk" style="width: 300px; height: 40px; border-radius: var(--radius-item)"></span>
          <div class="sk-lines">
            <span class="sk" style="width: 90px; height: 14px"></span>
            <span v-for="width in [180, 260, 290]" :key="width" class="sk" :style="{ width: `${width}px`, height: '16px' }"></span>
          </div>
        </div>
        <div class="channels">
          <div v-for="n in 2" :key="n" class="card channel sk-card">
            <span class="sk" style="width: 72px; height: 18px"></span>
            <span class="sk" style="width: 160px; height: 30px"></span>
            <span class="sk" style="width: 140px; height: 14px"></span>
          </div>
        </div>
      </div>
      <div class="sample">
        <span class="sk" style="width: 110px; height: 18px"></span>
        <div class="card">
          <div v-for="width in [120, 96, 110, 180, 88]" :key="width" class="sk-row">
            <span class="sk" :style="{ width: `${width}px`, height: '14px' }"></span>
            <span class="sk" style="width: 72px; height: 14px"></span>
          </div>
        </div>
      </div>
    </div>
  </template>

  <template v-else>
    <!-- A7 -->
    <div v-if="error?.code === 'llm_unavailable'" class="card message-card" role="alert">
      <AppIcon name="alert" :size="22" class="danger" />
      <div class="unavailable">
        <h1>Claude can't be reached right now.</h1>
        <p>Nothing was changed.</p>
        <button type="button" class="btn primary" @click="$emit('retry')"><AppIcon name="retry" /> Try again</button>
      </div>
    </div>

    <!-- A6, and Claude declining, whose reason is the API's message. Not a problem with the
         brief's own text: that one is shown under the editor. -->
    <div v-else-if="error && error.code !== 'validation_failed'" class="refused" role="alert">
      <h1>
        <AppIcon name="alert" :size="24" class="danger" />
        {{ error.code === 'rule_invalid' ? "We couldn't turn this brief into an audience." : error.message }}
      </h1>
      <ul v-if="error.problems.length">
        <li v-for="problem in error.problems" :key="problem.message">{{ problem.message }}</li>
      </ul>
      <p class="hint">
        <AppIcon name="info" :size="18" />
        You can choose people by city, by who added to cart, and by who purchased, within a number of days.
      </p>
    </div>

    <template v-if="rule && audience">
      <!-- A5 -->
      <h1 v-if="matched && !reachable" class="nobody tabular">
        {{ matched === 1 ? '1 person matches, but has not' : `${num(matched)} people match, but none of them has` }} opted in to SMS or
        email.
      </h1>

      <div class="top">
        <div class="who">
          <!-- A4 -->
          <h1 v-if="!matched" class="headline">No one matches.</h1>
          <h1 v-else-if="reachable" class="headline tabular">{{ num(shown) }} {{ matched === 1 ? 'person matches' : 'people match' }}</h1>

          <div v-if="rule.conditions.length" class="conditions">
            <div>People who …</div>
            <ul>
              <li v-for="(condition, i) in rule.conditions" :key="i" :class="{ rise: reachable }" :style="{ animationDelay: `${i * 80}ms` }">
                {{ condition.text }}
              </li>
            </ul>
          </div>
          <!-- A rule with no conditions: nothing in the brief could be applied, and that is why. -->
          <template v-else>
            <p class="reason">No one fits {{ quoted }}.</p>
            <p class="hint">
              <AppIcon name="info" :size="18" />
              You can choose people by city, by who added to cart, and by who purchased, within a number of days.
            </p>
          </template>
        </div>

        <div v-if="matched" class="channels" :class="{ rise: reachable }">
          <section v-for="channel in channels" :key="channel.name" class="card channel">
            <h2><AppIcon :name="channel.icon" :size="18" /> {{ channel.name }}</h2>
            <p class="receive tabular">
              <span>{{ num(channel.reach.reachable) }}</span> will receive
            </p>
            <p class="opted-out tabular">{{ num(channel.reach.no_consent) }} haven't opted in</p>
          </section>
        </div>
      </div>

      <section v-if="reachable && audience.sample.length" class="sample rise">
        <h2>A few of them</h2>
        <div class="card table">
          <table>
            <thead>
              <tr>
                <th scope="col">First name</th>
                <th scope="col">City</th>
                <th scope="col" class="narrow">SMS</th>
                <th scope="col" class="narrow">Email</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(person, i) in audience.sample" :key="i">
                <td class="name">{{ person.first_name }}</td>
                <td class="city">{{ person.city }}</td>
                <td v-for="(consent, channel) in { sms: person.sms_consent, email: person.email_consent }" :key="channel">
                  <span v-if="consent" class="yes"><AppIcon name="check" :size="18" :weight="2.5" /><span class="sr">Yes</span></span>
                  <span v-else class="no"><AppIcon name="cross" :size="18" /><span class="sr">Has not opted in</span></span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- A3. The sentence is about parts the audience leaves out, so not for a rule without conditions. -->
      <div v-if="rule.unmapped.length && rule.conditions.length" class="notice warning" role="note">
        <AppIcon name="alert" :size="18" />
        <span>
          <strong>Not applied: {{ quoted }}.</strong>
          {{ rule.unmapped.length === 1 ? 'This part of your brief' : 'These parts of your brief' }} couldn't be turned into a rule, so the
          audience is wider than {{ rule.unmapped.length === 1 ? 'it describes' : 'they describe' }}.
        </span>
      </div>

      <template v-if="!readOnly">
        <!-- A10 -->
        <div v-if="campaign.generating" class="notice" role="status">
          <AppIcon name="spinner" :size="18" class="spin accent" />
          <span>The messages are being written in another tab. This page will follow when they're ready.</span>
        </div>
        <div v-else class="actions">
          <!-- Disabled while the brief is being edited: it would write for the old brief. -->
          <button v-if="reachable" type="button" class="btn primary" :disabled="editing" @click="$emit('write')">Write the messages</button>
          <button v-else type="button" class="btn primary" :disabled="editing" @click="$emit('edit')"><AppIcon name="pencil" /> Edit brief</button>
        </div>
      </template>
    </template>

    <!-- A8 -->
    <p v-else-if="!error && !readOnly" class="hint">
      <AppIcon name="info" :size="18" />
      You can choose people by city, by who added to cart, and by who purchased, within a number of days.
    </p>
  </template>
</template>

<style scoped>
.reading {
  display: flex;
  align-items: center;
  gap: 10px;
  font: var(--text-h3);
}

.reading svg,
.accent {
  color: var(--accent);
}

.danger {
  color: var(--danger);
}

.stack {
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
}

.top {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: var(--space-6) var(--space-7);
}

.who {
  flex: 1 1 360px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.headline {
  font: var(--text-display);
  letter-spacing: -0.02em;
}

.nobody {
  max-width: 760px;
  font: var(--text-h1);
  letter-spacing: -0.02em;
  text-wrap: pretty;
}

.conditions {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.conditions > div {
  color: var(--ink-2);
  font: 500 14px/20px var(--font-sans);
}

.conditions ul {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.conditions li {
  display: flex;
  align-items: baseline;
  gap: 10px;
  font: 400 16px/24px var(--font-sans);
}

.conditions li::before {
  content: '';
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: var(--radius-pill);
  background: var(--ink);
  transform: translateY(-3px);
}

.reason {
  font: 400 16px/24px var(--font-sans);
}

.channels {
  flex: 1 1 480px;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-4);
}

.channels.rise,
.sample.rise {
  animation-delay: var(--dur-slow);
}

.channel {
  flex: 1 1 220px;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding: 20px;
}

.channel h2 {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font: var(--text-h3);
}

.channel h2 svg {
  color: var(--ink-2);
}

.receive {
  display: flex;
  align-items: baseline;
  gap: var(--space-2);
}

.receive span {
  font: var(--text-h1);
  letter-spacing: -0.02em;
}

.opted-out {
  padding-top: var(--space-3);
  border-top: 1px solid var(--line);
  color: var(--ink-3);
  font: var(--text-small);
}

.sample {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.sample h2 {
  font: var(--text-h3);
}

.table {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  box-sizing: content-box; /* as in the frames: the two narrow columns are 120px plus their padding */
  padding: var(--space-3) 20px;
  border-bottom: 1px solid var(--line);
  text-align: left;
}

th {
  padding-block: 10px;
  color: var(--ink-3);
  font: var(--text-caption);
}

.narrow {
  width: 120px;
}

tbody tr:last-child td {
  border-bottom: 0;
}

.name {
  font-weight: 600;
}

.city {
  color: var(--ink-2);
}

.yes,
.no {
  display: inline-flex;
}

.yes {
  color: var(--success);
}

.no {
  color: var(--ink-3);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: var(--space-3);
}

.unavailable {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--space-2);
}

.unavailable p {
  color: var(--ink-2);
}

.unavailable .btn {
  margin-top: var(--space-2);
}

.refused {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.refused h1 {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  font: var(--text-h1);
  letter-spacing: -0.02em;
}

.refused ul {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-left: 20px;
  list-style: disc;
  font: 400 16px/24px var(--font-sans);
}

.sk-lines {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.sk-card {
  gap: 14px;
}

.sk-row {
  display: flex;
  align-items: center;
  gap: var(--space-5);
  padding: var(--space-4) 20px;
}

.sk-row + .sk-row {
  border-top: 1px solid var(--line);
}
</style>
