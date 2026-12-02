<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from './AppIcon.vue'
import StatusLabel from './StatusLabel.vue'
import { ApiError, type Summary, createCampaign, listCampaigns } from './api'
import { age, codePoints, num } from './format'

const LIMIT = 2000 // docs/API.md; the server is the validator, this only spares a round trip
const SHOW_COUNT_AT = 0.9 // tokens.css, --counter-show-at

const examples = [
  ['Cart reminder in İstanbul', "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."],
  ['Thank recent buyers', 'Thank people in Ankara and İzmir who purchased in the last 14 days, and offer 10% off their next order.'],
  ['Win back after 60 days', "Remind people in Antalya who haven't purchased in the last 60 days that we miss them."],
]

const brief = defineModel<string>({ required: true })
const campaigns = ref<Summary[]>() // undefined while the list loads
const listFailed = ref(false)
const busy = ref(false)
const failure = ref('') // why the campaign was not created

const length = computed(() => codePoints(brief.value))
const tooLong = computed(() => length.value > LIMIT)
const counting = computed(() => length.value >= LIMIT * SHOW_COUNT_AT)

async function load() {
  listFailed.value = false
  try {
    campaigns.value = await listCampaigns()
  } catch {
    campaigns.value = undefined
    listFailed.value = true
  }
}

// pageshow, not onMounted: it also fires when Back restores this page from the browser's
// memory, where the list would be old and the box still locked.
addEventListener('pageshow', () => {
  busy.value = false
  load()
})

async function submit() {
  busy.value = true
  failure.value = ''
  try {
    const campaign = await createCampaign(brief.value)
    // The campaign's page finds the audience as it opens, on this visit only: a draft that is
    // opened later starts nothing by itself.
    sessionStorage.setItem('derive', String(campaign.id))
    location.assign(`/campaigns/${campaign.id}`)
  } catch (e) {
    failure.value = (e instanceof ApiError && e.problems[0]?.message) || 'Your text is still here.'
    busy.value = false
  }
}
</script>

<template>
  <header>
    <div class="column">Smart Campaign Composer</div>
  </header>

  <main class="column">
    <h1><label for="brief">What do you want to send?</label></h1>

    <form class="composer" :class="{ over: tooLong, busy }" @submit.prevent="submit">
      <textarea
        id="brief"
        v-model="brief"
        rows="5"
        placeholder="Example: Send a 30% discount reminder to people in İstanbul who added to cart in the last 30 days but didn't buy. Friendly and short."
        :readonly="busy"
        :aria-busy="busy"
        :aria-invalid="tooLong"
        :aria-describedby="counting ? 'brief-count' : undefined"
      ></textarea>

      <div class="examples">
        <span>Try an example</span>
        <button v-for="[label, text] in examples" :key="label" type="button" class="chip" :disabled="busy" @click="brief = text">
          {{ label }}
        </button>
      </div>

      <div v-if="failure" class="failure rise" role="alert">
        <AppIcon name="alert" :size="18" />
        <span><strong>Couldn't create the campaign.</strong> {{ failure }}</span>
      </div>

      <div class="foot">
        <p>Say who should get it, what the offer is, and the tone. Nothing is sent until you approve.</p>
        <div>
          <span v-if="counting" id="brief-count" class="count tabular" :class="{ over: tooLong }">
            <template v-if="tooLong">
              <AppIcon name="alert" />
              <span class="sr">Brief too long:</span>
            </template>
            {{ num(length) }} / {{ num(LIMIT) }}
          </span>
          <button class="btn primary" :disabled="busy || tooLong || !brief.trim()" :aria-busy="busy">
            <AppIcon v-if="busy" name="spinner" class="spin" />
            Find audience
          </button>
        </div>
      </div>
    </form>

    <section>
      <h2>Your campaigns</h2>

      <div v-if="listFailed" class="card list-failed" role="alert">
        <span><AppIcon name="alert" :size="18" /> Couldn't load your campaigns.</span>
        <button type="button" class="btn" @click="load"><AppIcon name="retry" /> Retry</button>
      </div>

      <template v-else-if="!campaigns">
        <ul class="card list" aria-busy="true">
          <li v-for="width in ['62%', '78%', '54%', '70%']" :key="width" class="row">
            <span class="label"><span class="sk pill"></span></span>
            <span class="brief"><span class="sk" :style="{ width, height: '14px' }"></span></span>
            <span class="age"><span class="sk" style="width: 72px; height: 14px"></span></span>
          </li>
        </ul>
        <span class="sr">Loading your campaigns</span>
      </template>

      <p v-else-if="!campaigns.length" class="empty">No campaigns yet. They will appear here.</p>

      <ul v-else class="card list">
        <li v-for="c in campaigns" :key="c.id">
          <a class="row" :class="c.status" :href="`/campaigns/${c.id}`">
            <span class="label"><StatusLabel :status="c.status" /></span>
            <span class="brief">{{ c.brief }}</span>
            <!-- One fact, for two statuses, once the backend sends the totals (item 12). -->
            <span class="fact tabular">
              <template v-if="c.delivery && c.status === 'sending'">
                <span
                  class="bar"
                  role="progressbar"
                  aria-label="Messages sent"
                  aria-valuemin="0"
                  :aria-valuemax="c.delivery.total"
                  :aria-valuenow="c.delivery.sent"
                >
                  <span :style="{ width: `${(100 * c.delivery.sent) / (c.delivery.total || 1)}%` }"></span>
                </span>
                <span>{{ num(c.delivery.sent) }} of {{ num(c.delivery.total) }} sent</span>
              </template>
              <span v-else-if="c.delivery && c.status === 'completed'">
                {{ num(c.delivery.sent) }} sent<template v-if="c.delivery.failed"> · {{ num(c.delivery.failed) }} failed</template>
              </span>
            </span>
            <span class="age">{{ age(c.created_at) }}</span>
            <AppIcon name="right" />
          </a>
        </li>
      </ul>
    </section>
  </main>
</template>

<style scoped>
header {
  border-bottom: 1px solid var(--line);
  background: var(--surface);
}

header .column {
  display: flex;
  align-items: center;
  min-height: 56px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

main {
  padding-block: 56px var(--space-8);
}

h1 {
  margin-bottom: var(--space-5);
  font: var(--text-h1);
  letter-spacing: -0.02em;
}

.composer {
  overflow: hidden;
  border: 1px solid var(--line-strong);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-1);
}

.composer:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent);
}

.composer.over {
  border-color: var(--danger);
}

textarea {
  display: block;
  width: 100%;
  min-height: 156px;
  padding: 20px var(--space-5) var(--space-3);
  border: 0;
  resize: vertical;
  background: var(--surface);
  color: var(--ink);
  font: var(--text-input);
}

textarea:focus-visible {
  outline: none;
}

.busy textarea,
.busy .examples {
  background: var(--sunken);
  color: var(--ink-2);
}

.examples {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-5) var(--space-4);
}

.examples > span {
  margin-right: var(--space-1);
  color: var(--ink-3);
  font: var(--text-caption);
}

.chip {
  height: 40px;
  padding: 0 14px;
  border: 1px solid var(--line-strong);
  border-radius: var(--radius-pill);
  background: var(--surface);
  color: var(--ink);
  font: 500 14px/20px var(--font-sans);
  cursor: pointer;
  transition: background-color var(--dur-fast) var(--ease-out);
}

.chip:hover {
  background: var(--bg);
}

.chip:disabled {
  border-color: var(--line);
  background: var(--surface);
  color: var(--ink-3);
  cursor: not-allowed;
}

.failure {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: var(--space-3) var(--space-5);
  border-top: 1px solid var(--danger-line);
  background: var(--danger-tint);
}

.failure svg,
.list-failed svg {
  color: var(--danger);
}

.foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3) var(--space-5);
  padding: var(--space-3) var(--space-3) var(--space-3) var(--space-5);
  border-top: 1px solid var(--line);
}

.foot p {
  flex: 1 1 320px;
  color: var(--ink-2);
  font: var(--text-small);
  text-wrap: pretty;
}

.foot div {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--space-4);
}

.count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--ink-2);
  font: 600 14px/20px var(--font-sans);
}

.count.over {
  color: var(--danger);
}

section {
  margin-top: 56px;
}

h2 {
  margin-bottom: var(--space-4);
  font: var(--text-h2);
  letter-spacing: -0.01em;
}

.list {
  overflow: hidden;
}

.list li + li {
  border-top: 1px solid var(--line);
}

.row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px var(--space-4);
  min-height: 68px;
  padding: var(--space-3) var(--space-4) var(--space-3) 20px;
  color: var(--ink);
  text-decoration: none;
}

a.row:hover {
  background: var(--bg);
}

.row > svg {
  color: var(--ink-3);
}

.label {
  flex: 0 0 164px;
  display: flex;
}

/* 200px where H1 has 280px: with 280 the row is 46px wider than Home's own column, and the
   frame itself wraps the age and the arrow under the status label at 1280. */
.brief {
  flex: 1 1 200px;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cancelled .brief {
  color: var(--ink-3);
}

.fact {
  flex: 0 0 196px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--ink-2);
  font: var(--text-small);
}

.age {
  flex: 0 0 104px;
  display: flex;
  justify-content: flex-end;
  color: var(--ink-3);
  font: var(--text-small);
}

.bar {
  flex: none;
  width: 72px;
  height: 6px;
  overflow: hidden;
  border-radius: var(--radius-pill);
  background: var(--track);
}

.bar span {
  display: block;
  height: 100%;
  border-radius: var(--radius-pill);
  background: var(--delivery-sent);
}

.sk.pill {
  width: 112px;
  height: 28px;
  border-radius: var(--radius-pill);
}

.empty {
  padding: 40px var(--space-5);
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius-lg);
  color: var(--ink-2);
  text-align: center;
}

.list-failed {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3) var(--space-4);
  padding: 20px 20px 20px var(--space-5);
}

.list-failed span {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>
