<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import AppIcon from './AppIcon.vue'
import ContentStep from './ContentStep.vue'
import RollingNumber from './RollingNumber.vue'
import { type Campaign, followDelivery } from './api'
import { failureLine, phaseOf, secondsLeft, share, toSend, waiting } from './delivery'
import { clock, lasting, num } from './format'

// The Delivery step (D1 to D7): is it going, how far along is it, did anything go wrong, who
// was left out. Live while the campaign is sending, one snapshot a second; afterwards it is
// the campaign's record. Every number is the server's.
const campaign = defineModel<Campaign>({ required: true })

const reconnecting = ref(false) // D7: the stream is away, and the last numbers stay on screen
const open = ref(false) // "What was sent"
const seen = ref(false) // it was opened once: the email is not asked for before that

const delivery = computed(() => campaign.value.delivery!)
const phase = computed(() => phaseOf(campaign.value.status, delivery.value))
const done = computed(() => phase.value === 'completed')
// "Finishing up" shows no time left, even while a rate is still measured: the retries wait on their backoff.
const left = computed(() => (phase.value === 'sending' ? secondsLeft(delivery.value) : undefined))
const retrying = computed(() => delivery.value.channels.sms.retry + delivery.value.channels.email.retry)
const took = computed(() => (Date.parse(campaign.value.completed_at!) - Date.parse(campaign.value.approved_at!)) / 1000)

const channels = computed(() =>
  (['sms', 'email'] as const).map((key) => {
    const c = delivery.value.channels[key]
    return {
      key,
      name: key === 'sms' ? 'SMS' : 'Email',
      c,
      total: toSend(c),
      legend: [
        { word: 'Waiting', n: waiting(c) },
        { word: 'Retrying', n: c.retry },
        { word: 'Failed', n: c.failed },
      ],
    }
  }),
)

let unfollow = () => {}
onMounted(() => {
  // Only a sending campaign has a stream to follow: a completed one arrived with its delivery.
  if (campaign.value.status !== 'sending') return
  unfollow = followDelivery(
    String(campaign.value.id),
    // A snapshot is three fields of the campaign under the same names, so it merges into it.
    (snapshot) => {
      reconnecting.value = false
      campaign.value = { ...campaign.value, ...snapshot }
    },
    () => (reconnecting.value = true),
  )
})
onBeforeUnmount(() => unfollow())
</script>

<template>
  <div class="delivery" :class="{ stale: reconnecting }">
    <div class="head">
      <div class="top">
        <h1 class="tabular">
          <AppIcon v-if="done" name="check" :size="24" :weight="2.2" class="tick draw" />
          <AppIcon v-else-if="phase === 'finishing'" name="hourglass" :size="24" :weight="2.2" class="live flip" />
          <AppIcon v-else name="plane" :size="24" :weight="2.2" class="live fly" />
          <span>{{ { sending: 'Sending', finishing: 'Finishing up', completed: 'Completed' }[phase] }}</span>
          <span class="sep" aria-hidden="true">·</span>
          <span class="count"><RollingNumber :value="delivery.sent" /> of {{ num(delivery.total) }} {{ delivery.total === 1 ? 'message' : 'messages' }} sent</span>
        </h1>
        <div class="side tabular">
          <span v-if="reconnecting" class="badge" role="status"><AppIcon name="spinner" :size="14" class="spin" /> Reconnecting…</span>
          <template v-else-if="left">about {{ lasting(left) }} left</template>
        </div>
      </div>
      <div class="bar" role="progressbar" aria-label="Messages sent" aria-valuemin="0" :aria-valuemax="delivery.total" :aria-valuenow="delivery.sent">
        <span class="sent" :style="{ width: share(delivery.sent, delivery.total) }"></span>
      </div>
      <p class="line tabular">
        <template v-if="done">Started {{ clock(campaign.approved_at!) }} · took {{ lasting(took) }}</template>
        <!-- Reassurance, not a problem: nobody has to do anything about a retry. -->
        <template v-else-if="retrying">
          <AppIcon name="retry" class="turn" /> {{ retrying === 1 ? '1 is' : `${num(retrying)} are` }} being retried automatically.
        </template>
      </p>
    </div>

    <div class="channels">
      <section v-for="{ key, name, c, total, legend } in channels" :key="key" class="card channel">
        <h2><AppIcon :name="key" :size="18" /> {{ name }}</h2>
        <p class="amount tabular">
          <span class="big tabular"><RollingNumber :value="c.sent" /></span>
          <span>of {{ num(total) }} sent</span>
        </p>
        <!-- Failed is hatched, so it differs from Sent by pattern as well as colour. The track is what waits. -->
        <div class="bar parts" role="img" :aria-label="`${num(c.sent)} sent, ${num(c.retry)} retrying, ${num(c.failed)} failed, ${num(waiting(c))} waiting`">
          <span v-if="c.sent" class="sent" :style="{ width: share(c.sent, total) }"></span>
          <span v-if="c.retry" class="retry pulse" :style="{ width: share(c.retry, total) }"></span>
          <span v-if="c.failed" class="failed" :style="{ width: share(c.failed, total) }"></span>
        </div>
        <!-- Zero counts stay while sending and go on completion. -->
        <Transition name="gone">
          <div v-if="!done || c.failed" class="legend tabular">
            <template v-for="{ word, n } in legend" :key="word">
              <Transition name="gone">
                <span v-if="!done || n">
                  <i :class="word.toLowerCase()" aria-hidden="true"></i> {{ word }} <strong><RollingNumber :value="n" /></strong>
                </span>
              </Transition>
            </template>
          </div>
        </Transition>
        <div v-if="!done" class="speed tabular">{{ phase === 'sending' && c.rate_per_second ? `about ${num(c.rate_per_second)} a second` : '' }}</div>
        <p v-if="c.skipped" class="skipped tabular">{{ num(c.skipped) }} skipped, haven't opted in</p>
      </section>
    </div>

    <section v-if="delivery.failures.length" class="failures">
      <h2><AppIcon name="alert" :size="18" /> Couldn't be sent</h2>
      <ul>
        <li v-for="failure in delivery.failures" :key="failure.channel + failure.reason" class="tabular">
          <strong>{{ failureLine(failure)[0] }}</strong>
          <span>{{ failureLine(failure)[1] }}</span>
        </li>
      </ul>
    </section>

    <!-- D6: both previews of the Messages step, read-only. -->
    <section class="card what">
      <h2>
        <button type="button" :aria-expanded="open" aria-controls="what-was-sent" @click="((seen = true), (open = !open))">
          What was sent
          <AppIcon name="down" :size="18" :class="{ up: open }" />
        </button>
      </h2>
      <div id="what-was-sent" class="fold" :class="{ open }" :inert="!open">
        <div>
          <div class="messages"><ContentStep v-if="seen" :model-value="campaign" :streaming="false" :start="false" /></div>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.delivery,
.head {
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}

.head {
  gap: var(--space-3);
}

.top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2) var(--space-5);
}

h1 {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-1) 10px;
  font: var(--text-h1);
  letter-spacing: -0.02em;
}

.live {
  color: var(--accent);
}

.tick {
  color: var(--success);
}

.sep {
  color: var(--ink-3);
}

.side,
.line {
  color: var(--ink-2);
}

.badge {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  height: 28px;
  padding: 0 var(--space-3) 0 10px;
  border-radius: var(--radius-pill);
  background: var(--sunken);
  color: var(--ink);
  font-size: 13px;
  font-weight: 600;
  line-height: 18px;
}

.badge svg,
.channel h2 svg,
.what svg {
  color: var(--ink-2);
}

/* Every bar glides to its new value over the second between two snapshots. */
.bar {
  display: flex;
  gap: 2px;
  height: 10px;
  overflow: hidden;
  border-radius: var(--radius-pill);
  background: var(--track);
}

.bar span {
  flex: none;
  transition: width var(--dur-tick) var(--ease-linear);
}

.parts span {
  min-width: 4px;
}

/* The frames let no part shrink, so near the end the parts and their gaps are wider than the
   bar and the last one, Failed, is cut off: 1.6 of its 4px showed. Sent gives up those pixels. */
.parts .sent {
  flex-shrink: 1;
}

.sent {
  background: var(--delivery-sent);
}

.retry,
.retrying {
  background: var(--delivery-retrying);
}

.failed {
  background: var(--delivery-failed-hatch);
}

.line {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  min-height: 22px;
}

.line svg {
  color: var(--warning);
}

.channels {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-4);
}

.channel {
  flex: 1 1 320px;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding: 20px;
}

h2 {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font: var(--text-h3);
}

.amount {
  display: flex;
  align-items: baseline;
  gap: var(--space-2);
}

.big {
  font: var(--text-h1);
  letter-spacing: -0.02em;
}

.legend {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1) 20px;
  min-height: 20px;
  color: var(--ink-2);
  font: var(--text-small);
}

.legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.legend i {
  width: 10px;
  height: 10px;
  border: 1px solid transparent;
  border-radius: var(--radius-bar);
}

.legend .waiting {
  border-color: var(--line-strong);
  background: var(--delivery-waiting);
}

.gone-leave-active {
  transition: opacity var(--dur-slow) var(--ease-out);
}

.gone-leave-to {
  opacity: 0;
}

.speed {
  min-height: 18px;
  color: var(--ink-3);
  font: 400 13px/18px var(--font-sans);
}

.skipped {
  padding-top: var(--space-3);
  border-top: 1px solid var(--line);
  color: var(--ink-3);
  font: var(--text-small);
}

.failures {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.failures h2 svg {
  color: var(--danger);
}

.failures li {
  display: flex;
  align-items: baseline;
  gap: var(--space-3);
  padding: 10px 0;
}

.failures li:not(:last-child) {
  border-bottom: 1px solid var(--line);
}

.failures strong {
  flex: 0 0 84px;
}

.what {
  overflow: hidden;
}

.what button {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  min-height: 56px;
  padding: 0 20px;
  border: 0;
  background: transparent;
  color: var(--ink);
  font: var(--text-h3);
  text-align: left;
  cursor: pointer;
}

.what button svg {
  transition: transform var(--dur-slow) var(--ease-out);
}

.what .up {
  transform: rotate(180deg);
}

/* Opens by height: a grid row can be animated from nothing to its content, a height cannot. */
.fold {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows var(--dur-slow) var(--ease-out);
}

.fold.open {
  grid-template-rows: 1fr;
}

.fold > div {
  overflow: hidden;
}

/* D6 fades the phone into the page's grey, which shows as a band on this white card. */
.messages {
  --under: var(--surface);
  padding: var(--space-2) 20px var(--space-5);
}

/* D7: the numbers and the bars dim and hold their last value, and what moved stands still. */
.count,
.amount,
.legend,
.bar,
.live {
  transition:
    color var(--dur-base) var(--ease-out),
    opacity var(--dur-base) var(--ease-out);
}

.stale .count,
.stale .amount,
.stale .legend,
.stale .live {
  color: var(--ink-3);
}

.stale .bar {
  opacity: 0.5;
}

.stale .live,
.stale .pulse,
.stale .turn {
  animation: none;
}
</style>
