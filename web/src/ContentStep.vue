<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import CharCounter from './CharCounter.vue'
import { ApiError, type Campaign, type Content, type ContentEvent, type Problem, checkContent, emailPreviewURL, generateContent, saveContent } from './api'
import SampleText from './SampleText.vue'
import { duration, num } from './format'
import { advance, empty, fields, variable } from './reveal'

// The Messages step: Claude writes an SMS and an email onto the screen, and the marketer
// edits them or asks for changes. What is saved is the server's: its numbers in the counters,
// its words under a text it refuses, its HTML in the email window.
const props = defineProps<{ start: boolean }>() // "Write the messages" was pressed on the Audience step
const campaign = defineModel<Campaign>({ required: true })
const streaming = defineModel<boolean>('streaming', { required: true }) // this tab's generation is running
const emit = defineEmits<{
  adopt: [campaign: Campaign] // a refusal's campaign: the page shows it and says what changed
  stop: [] // a first generation was stopped, so there is nothing to show here
  editBrief: []
  review: []
}>()

type Checked = { problems: Problem[]; lengths?: NonNullable<Campaign['lengths']> }
type Failure = { code: string; message: string; problems: Problem[]; draft: Content | null }

const NOTE_LIMIT = 500
const SHOW_COUNT_AT = 0.9 // tokens.css, --counter-show-at
const PACE = 40 // characters a second (design/README.md, motion)
const still = matchMedia('(prefers-reduced-motion: reduce)').matches

const id = String(campaign.value.id)
const saved = computed(() => campaign.value.content)
// After approval this is "What was sent" on the Delivery step (D6): the two previews and nothing else.
const sent = computed(() => campaign.value.status === 'sending' || campaign.value.status === 'completed')
const readOnly = computed(() => campaign.value.status === 'cancelled' || sent.value)
const elsewhere = computed(() => campaign.value.generating && !streaming.value) // another tab is writing
const person = computed(() => campaign.value.audience?.sample[0]?.first_name) // whom the previews are for

// A generation: the attempt's text as it arrived, and as much of it as is on screen.
let arrived = empty()
const shown = ref(empty())
const attempt = ref({ n: 1, of: 3 })
const reason = ref('') // why the attempt before this one was refused
const rejected = ref(false) // the refused text is fading out
const edge = ref(false) // the bubble's edge says "refused" for a moment
const failure = ref<Failure>()
const fresh = ref(false) // the text on screen was just written, and the layout takes over from it
let abort: AbortController | undefined
let timers: ReturnType<typeof setTimeout>[] = []
let frame = 0

// The editor, and the server's last word on the texts in it or on a draft that failed.
const editing = ref(false)
const form = reactive(empty())
const checked = ref<Checked>()
const waiting = ref(false) // an edit that is not counted yet
const saving = ref(false)
const stale = ref(false) // the save met a newer version
const refusal = ref('') // a refusal that is not about one text
const focused = ref<keyof Content>('sms') // where "Insert first name" puts it
let countTimer: ReturnType<typeof setTimeout> | undefined
let asked = 0 // the newest count; an older answer is dropped

const asking = ref(false) // the note field is open
const note = ref('')

const phone = ref(false) // the email window's width
const preview = ref<HTMLIFrameElement>()
const loaded = ref<number>() // the version whose layout has arrived
const inWindow = computed(() => view.value === 'ready' && loaded.value === campaign.value.content_version)

const view = computed(() => {
  if (streaming.value) return 'writing'
  if (editing.value) return 'editing'
  if (saved.value) return 'ready'
  if (failure.value) return failure.value.draft ? 'failed' : 'card'
  return undefined
})

// The three texts in the previews. The editor has its own.
const texts = computed(() => (view.value === 'writing' ? shown.value : (saved.value ?? failure.value?.draft ?? empty())))
// The field being written: the caret stands at its end.
const active = computed(() => (view.value === 'writing' ? [...fields].reverse().find((field) => shown.value[field]) : undefined))

const problems = computed(() => (view.value === 'editing' || view.value === 'failed' ? (checked.value?.problems ?? failure.value?.problems ?? []) : []))
const problemsOf = (field: keyof Content) => problems.value.filter((problem) => problem.field === field)
const lengths = computed(() => {
  if (view.value === 'writing') return undefined
  if (view.value === 'ready') return campaign.value.lengths ?? undefined
  return checked.value?.lengths ?? (saved.value && !failure.value ? (campaign.value.lengths ?? undefined) : undefined)
})

const headline = computed(() => {
  const code = failure.value?.code
  if (code === 'llm_refused') return 'Claude declined to write these messages.'
  if (code === 'llm_unavailable') return "Claude can't be reached right now."
  if (code === 'dropped') return 'The connection dropped while writing.'
  return code === 'internal' ? 'Something went wrong on our side.' : failure.value?.message
})

const later = (run: () => void, ms: number) => timers.push(setTimeout(run, ms))

// The paced reveal: text comes out of the buffer at a steady pace, however it arrived.
let last = 0
let owed = 0
function pace(now: number) {
  owed += ((now - last) * PACE) / 1000
  last = now
  const whole = Math.floor(owed)
  owed -= whole
  if (whole && !rejected.value) reveal(whole)
  frame = requestAnimationFrame(pace)
}

// The bubble and the email body grow by height when their text takes another line.
const bubble = ref<HTMLElement>()
const body = ref<HTMLElement>()
const fast = duration('--dur-fast')
watch(shown, async () => {
  if (!fast) return
  const boxes = [bubble.value, body.value]
  const before = boxes.map((box) => box?.offsetHeight)
  await nextTick()
  boxes.forEach((box, i) => {
    const from = before[i]
    if (from && box!.isConnected && box!.offsetHeight !== from) box!.animate({ height: [from + 'px', box!.offsetHeight + 'px'] }, fast)
  })
})

function reveal(budget: number) {
  const next = advance(shown.value, arrived, budget)
  if (fields.some((field) => next[field] !== shown.value[field])) shown.value = next
}

// With a note Claude changes the saved messages; without one it writes from the brief.
async function generate(instruction?: string) {
  failure.value = checked.value = undefined
  editing.value = asking.value = rejected.value = edge.value = false
  reason.value = ''
  arrived = empty()
  shown.value = empty()
  attempt.value = { n: 1, of: 3 }
  abort = new AbortController()
  streaming.value = true
  if (!still) {
    last = performance.now()
    owed = 0
    frame = requestAnimationFrame(pace)
  }
  let final = false
  try {
    for await (const event of generateContent(id, campaign.value.content_version, instruction, abort.signal)) {
      if (event.type === 'attempt') {
        attempt.value = { n: event.attempt, of: event.max_attempts }
        arrived = empty()
        if (!rejected.value) shown.value = empty() // a refused text leaves by itself, below
      } else if (event.type === 'delta') {
        arrived[event.field] += event.text
        if (still) reveal(Infinity)
      } else if (event.type === 'invalid') reject(event)
      else if (event.type === 'validated') {
        final = fresh.value = true
        note.value = ''
        campaign.value = event.campaign
      } else {
        final = true
        // The campaign was approved or cancelled meanwhile.
        if (event.code === 'conflict' && event.campaign) adopt(event.campaign)
        else fail({ ...event, draft: saved.value ? null : event.draft })
      }
    }
    if (!final) fail({ code: 'dropped', message: '', problems: [], draft: null })
  } catch (e) {
    if (abort.signal.aborted) {
      if (!saved.value) emit('stop')
    } else if (e instanceof ApiError && e.code === 'audience_empty') {
      // The campaign that comes back looks the same, so the card says why nothing was written.
      if (e.campaign) emit('adopt', e.campaign)
      fail({ code: e.code, message: e.message, problems: [], draft: null })
    } else if (e instanceof ApiError && e.campaign) adopt(e.campaign)
    else fail({ code: e instanceof ApiError ? e.code : 'dropped', message: e instanceof Error ? e.message : '', problems: [], draft: null })
  }
  cancelAnimationFrame(frame)
  timers.forEach(clearTimeout)
  timers = []
  rejected.value = edge.value = false
  streaming.value = false
}

// The attempt's text failed the check. It fades out, the bubble's edge marks it, and the
// next attempt streams in. Under reduced motion the token is 0ms and the text is replaced at once.
function reject(event: Extract<ContentEvent, { type: 'invalid' }>) {
  reason.value = event.problems[0]?.message ?? ''
  rejected.value = true
  later(() => {
    rejected.value = false
    shown.value = empty()
    edge.value = true
    later(() => (edge.value = false), 1200)
  }, duration('--dur-base'))
}

// A refusal carries the campaign as it is now: the page shows it and says what changed. With
// no messages in it there is nothing to show on this step.
function adopt(current: Campaign) {
  emit('adopt', current)
  if (!current.content) emit('stop')
}

function fail(to: Failure) {
  failure.value = to
  // The failed event carries problems and no lengths: the counters ask for them once.
  if (to.draft) count(to.draft)
}

async function count(of: Content) {
  const mine = ++asked
  try {
    const answer = await checkContent(id, of)
    if (mine === asked) checked.value = answer
  } catch (e) {
    if (mine === asked && e instanceof ApiError && e.campaign) emit('adopt', e.campaign)
  }
  if (mine === asked) waiting.value = false
}

function edit() {
  Object.assign(form, saved.value ?? failure.value?.draft)
  // Saved text starts from the saved lengths. A failed draft keeps what the server said of it.
  if (saved.value) failure.value = checked.value = undefined
  asking.value = stale.value = false
  refusal.value = ''
  editing.value = true
  nextTick(() => document.getElementById('sms-edit')?.focus())
}

// The counters follow the typing with a short delay, because they are the server's.
function typed() {
  waiting.value = true
  clearTimeout(countTimer)
  countTimer = setTimeout(() => count({ ...form }), 300)
}

function insertName() {
  const field = document.getElementById({ sms: 'sms-edit', email_subject: 'subject-edit', email_body: 'body-edit' }[focused.value]) as HTMLTextAreaElement
  field.setRangeText(variable, field.selectionStart, field.selectionEnd, 'end')
  form[focused.value] = field.value
  field.focus()
  typed()
}

function leaveEditor() {
  clearTimeout(countTimer)
  asked++ // a count on its way must not land after this
  waiting.value = editing.value = stale.value = false
  refusal.value = ''
  nextTick(() => document.getElementById('edit')?.focus()) // focus goes back to where the editor was opened
}

function discard() {
  leaveEditor()
  if (failure.value?.draft) count(failure.value.draft) // back to the draft, and to its numbers
}

async function save() {
  saving.value = true
  refusal.value = ''
  try {
    campaign.value = await saveContent(id, campaign.value.content_version, { ...form })
    failure.value = checked.value = undefined
    leaveEditor()
  } catch (e) {
    if (!(e instanceof ApiError)) refusal.value = "The messages couldn't be saved. Check your connection and try again."
    else if (e.code === 'stale_version' && e.campaign) {
      // The marketer's text stays, with the new version under it: saving again overwrites knowingly.
      campaign.value = e.campaign
      stale.value = true
    } else if (e.status === 422) {
      checked.value = { problems: e.problems, lengths: checked.value?.lengths }
      clearTimeout(countTimer)
      count({ ...form }) // the lengths that go with those problems
    } else {
      // The text stays in its editor, whatever became of the campaign.
      if (e.campaign) emit('adopt', e.campaign)
      refusal.value = e.message
    }
  }
  saving.value = false
}

async function ask() {
  asking.value = !asking.value
  await nextTick()
  document.getElementById('note')?.focus()
}

// The email window hugs the email: the page reads the height of the document in it. That is
// what allow-same-origin in the sandbox is for; no script runs in there with or without it.
function fit() {
  const el = preview.value
  const height = el?.contentDocument?.documentElement?.scrollHeight
  if (!el || !height) return
  el.style.height = '0' // a document is never shorter than its window, so measure it in none
  el.style.height = el.contentDocument!.documentElement.scrollHeight + 'px'
}

function arrive() {
  fit()
  loaded.value = campaign.value.content_version
  fresh.value = false
}

const resized = new ResizeObserver(() => inWindow.value && fit())
watch(preview, (el) => {
  resized.disconnect()
  if (el) resized.observe(el)
})

onMounted(() => {
  if (props.start && !saved.value && campaign.value.status === 'audience_ready') generate()
})
onBeforeUnmount(() => {
  abort?.abort()
  cancelAnimationFrame(frame)
  timers.forEach(clearTimeout)
  clearTimeout(countTimer)
  resized.disconnect()
})
</script>

<template>
  <!-- M7, M8: nothing was written and nothing is saved. -->
  <div v-if="view === 'card'" class="card message-card" role="alert">
    <AppIcon v-if="failure!.code === 'llm_refused'" name="stopped" :size="22" class="quiet" />
    <AppIcon v-else name="alert" :size="22" class="danger" />
    <div class="words">
      <h1>{{ headline }}</h1>
      <p>{{ failure!.code === 'llm_refused' ? 'Try changing the brief.' : 'Nothing was saved.' }}</p>
      <div>
        <button v-if="failure!.code === 'llm_refused'" type="button" class="btn primary" @click="emit('editBrief')"><AppIcon name="pencil" /> Edit brief</button>
        <button v-else type="button" class="btn primary" @click="generate()"><AppIcon name="retry" /> Try again</button>
      </div>
    </div>
  </div>

  <template v-else-if="view">
    <!-- M1 to M3, M5, M12: the status line, while Claude works. It folds away when the writing ends. -->
    <Transition name="fold">
      <div v-if="view === 'writing'" class="status">
        <div class="what" role="status">
          <AppIcon name="spinner" :size="18" class="spin accent" />
          <span>{{ reason ? `${reason} Claude is rewriting it.` : 'Claude is writing…' }}</span>
          <span v-if="attempt.n > 1" class="pill tabular">Attempt {{ attempt.n }} of {{ attempt.of }}</span>
        </div>
        <button type="button" class="btn small" @click="abort?.abort()"><AppIcon name="stop" /> Stop</button>
      </div>
    </Transition>

    <!-- M6: the last draft stays on screen, to try again or to fix by hand. -->
    <div v-if="view === 'failed'" class="banner danger rise" role="alert">
      <div class="said">
        <AppIcon name="alert" :size="18" />
        <strong>{{ failure!.message }}</strong>
      </div>
      <div class="buttons">
        <button type="button" class="btn" @click="generate()"><AppIcon name="retry" /> Try again</button>
        <button id="edit" type="button" class="btn primary" @click="edit"><AppIcon name="pencil" /> Edit it yourself</button>
      </div>
    </div>

    <!-- M12, failed: the saved messages are back. -->
    <div v-else-if="view === 'ready' && failure" class="banner danger rise" role="alert">
      <div class="said">
        <AppIcon name="alert" :size="18" />
        <span><strong>Couldn't write a new version.</strong> Your previous messages are unchanged.</span>
      </div>
    </div>

    <!-- M13 -->
    <div v-if="elsewhere && view === 'ready'" class="banner info rise" role="status">
      <div class="said">
        <AppIcon name="spinner" :size="18" class="spin" />
        <span>A new version is being written in another tab. This page will update when it's ready.</span>
      </div>
    </div>

    <div class="previews" :class="{ rejected }">
      <section class="sms" aria-label="SMS preview">
        <h2><AppIcon name="sms" :size="18" /> SMS</h2>
        <!-- The top half of a phone. -->
        <div class="half">
          <div class="phone">
            <div class="bar tabular" aria-hidden="true">
              <span>14:02</span>
              <svg width="46" height="12" viewBox="0 0 46 12" fill="currentColor">
                <rect x="0" y="8" width="3" height="4" rx="1" />
                <rect x="5" y="5.5" width="3" height="6.5" rx="1" />
                <rect x="10" y="3" width="3" height="9" rx="1" />
                <rect x="15" y="0" width="3" height="12" rx="1" />
                <rect x="24.5" y="1" width="18" height="10" rx="3" fill="none" stroke="currentColor" />
                <rect x="26.5" y="3" width="11" height="6" rx="1.5" />
                <rect x="44" y="4" width="2" height="4" rx="1" />
              </svg>
            </div>
            <div class="sender">YOURSTORE</div>
            <div class="thread">
              <template v-if="view === 'editing'">
                <label for="sms-edit" class="sr">SMS text</label>
                <textarea
                  id="sms-edit"
                  v-model="form.sms"
                  class="bubble"
                  rows="6"
                  :aria-invalid="problemsOf('sms').length > 0"
                  @focus="focused = 'sms'"
                  @input="typed"
                ></textarea>
              </template>
              <!-- Dots and skeletons mean "being written". A draft that failed with a text missing shows it empty. -->
              <div v-else-if="view === 'writing' && !texts.sms" class="bubble typing" role="status">
                <span class="sr">Claude is writing</span>
                <span v-for="n in 3" :key="n" class="dot" :style="{ animationDelay: (n - 1) * 200 + 'ms' }"></span>
              </div>
              <div v-else ref="bubble" class="bubble" :class="{ edge }">
                <SampleText class="text" :text="texts.sms" :name="person" />
                <span v-if="active === 'sms'" class="caret" aria-hidden="true"></span>
              </div>
            </div>
          </div>
          <div class="below" aria-hidden="true"></div>
        </div>
        <CharCounter v-if="!sent" label="SMS" :length="lengths?.sms" :waiting="waiting" :problems="problemsOf('sms')" />
      </section>

      <section class="email" :aria-label="view === 'editing' ? 'Email' : 'Email preview'">
        <div class="top">
          <h2><AppIcon name="email" :size="18" /> Email</h2>
          <div v-if="view !== 'editing' && !sent" class="switch" role="group" aria-label="Preview width">
            <button v-for="narrow in [true, false]" :key="String(narrow)" type="button" :aria-pressed="phone === narrow" @click="phone = narrow">
              <AppIcon v-if="phone === narrow" name="check" :size="14" :weight="2.5" />
              {{ narrow ? 'Phone' : 'Desktop' }}
            </button>
          </div>
        </div>

        <div class="card window">
          <dl>
            <div>
              <dt>From</dt>
              <dd>Your Store</dd>
            </div>
            <div v-if="person">
              <dt>To</dt>
              <dd>{{ person }}</dd>
            </div>
            <div v-if="view !== 'editing'">
              <dt>Subject</dt>
              <dd class="subject">
                <span v-if="view === 'writing' && !texts.email_subject" class="sk" style="width: 280px; max-width: 100%; height: 14px"></span>
                <template v-else>
                  <SampleText class="text" :text="texts.email_subject" :name="person" />
                  <span v-if="active === 'email_subject'" class="caret" aria-hidden="true"></span>
                </template>
              </dd>
            </div>
          </dl>

          <!-- M9: the compose form. -->
          <div v-if="view === 'editing'" class="compose">
            <label for="subject-edit">Subject</label>
            <input
              id="subject-edit"
              v-model="form.email_subject"
              type="text"
              :aria-invalid="problemsOf('email_subject').length > 0"
              @focus="focused = 'email_subject'"
              @input="typed"
            />
            <label for="body-edit">Body</label>
            <textarea
              id="body-edit"
              v-model="form.email_body"
              rows="9"
              :aria-invalid="problemsOf('email_body').length > 0"
              @focus="focused = 'email_body'"
              @input="typed"
            ></textarea>
            <p v-for="problem in problemsOf('email_body')" :key="problem.message" class="problem" role="alert">
              <AppIcon name="alert" /> <span>{{ problem.message }}</span>
            </p>
          </div>

          <div v-else class="stage" :class="{ narrow: phone }">
            <div ref="body" class="sheet">
              <!-- The saved email is the server's HTML, the bytes the worker sends, in a sandbox. -->
              <iframe
                v-if="view === 'ready'"
                :key="campaign.content_version"
                ref="preview"
                :class="{ loaded: inWindow }"
                :src="emailPreviewURL(id)"
                sandbox="allow-same-origin"
                title="The email as it is sent"
                @load="arrive"
              ></iframe>
              <!-- Until it is in the window: a skeleton, or the text. A draft is plain text, while
                   it streams and after it failed (item 13, cut 2), and so is what was just written. -->
              <template v-if="!inWindow">
                <div v-if="view === 'writing' ? !texts.email_body : view === 'ready' && !fresh" class="lines" aria-hidden="true">
                  <span v-for="(width, i) in ['120px', '', '100%', '92%', '64%', '', '140px']" :key="i" :class="{ sk: width }" :style="{ width }"></span>
                </div>
                <div v-else class="plain">
                  <SampleText class="text" :text="texts.email_body" :name="person" />
                  <span v-if="active === 'email_body'" class="caret" aria-hidden="true"></span>
                </div>
              </template>
            </div>
          </div>
        </div>

        <p v-for="problem in view === 'failed' ? problemsOf('email_body') : []" :key="problem.message" class="problem" role="alert">
          <AppIcon name="alert" /> <span>{{ problem.message }}</span>
        </p>
        <CharCounter v-if="!sent" label="Subject" :length="lengths?.email_subject" :waiting="waiting" :problems="problemsOf('email_subject')" />
      </section>
    </div>

    <template v-if="view !== 'writing'">
      <p v-if="!sent" class="how"><AppIcon name="info" /> Counted with the longest first name in your audience, so it fits everyone.</p>

      <!-- M14 -->
      <div v-if="stale" class="banner warning rise" role="status">
        <div class="said">
          <AppIcon name="alert" :size="18" />
          <span><strong>The messages changed in another tab.</strong> Save again to replace that version.</span>
        </div>
      </div>
      <div v-if="refusal" class="banner danger rise" role="alert">
        <div class="said"><AppIcon name="alert" :size="18" /> {{ refusal }}</div>
      </div>

      <div v-if="view === 'editing'" class="actions">
        <div>
          <button type="button" class="btn" @click="insertName"><AppIcon name="plus" /> Insert first name</button>
        </div>
        <div>
          <button type="button" class="btn" :disabled="saving" @click="discard">Discard</button>
          <button type="button" class="btn primary" :disabled="saving" :aria-busy="saving" @click="save">Save</button>
        </div>
      </div>
      <div v-else-if="view === 'ready' && !readOnly" class="actions">
        <div>
          <button id="edit" type="button" class="btn" :disabled="elsewhere" @click="edit"><AppIcon name="pencil" /> Edit</button>
          <button type="button" class="btn" :aria-expanded="asking" :disabled="elsewhere" @click="ask">Ask for changes</button>
        </div>
        <div>
          <button type="button" class="btn primary" :disabled="elsewhere" @click="emit('review')">Review and send</button>
        </div>
      </div>

      <!-- M11 -->
      <form v-if="asking && view === 'ready'" class="card ask" @submit.prevent="generate(note.trim())">
        <label for="note">Ask for changes</label>
        <textarea id="note" v-model="note" rows="2" :maxlength="NOTE_LIMIT" placeholder="Shorter, and say the discount ends on Sunday"></textarea>
        <div>
          <p>This writes all three texts again and replaces the current ones.</p>
          <span v-if="note.length >= NOTE_LIMIT * SHOW_COUNT_AT" class="count tabular">{{ num(note.length) }} / {{ num(NOTE_LIMIT) }}</span>
          <button class="btn primary" :disabled="!note.trim() || elsewhere">Rewrite</button>
        </div>
      </form>
    </template>
  </template>
</template>

<style scoped>
.words {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.words p {
  color: var(--ink-2);
}

.words div {
  padding-top: var(--space-2);
}

.quiet {
  color: var(--ink-2);
}

.danger,
.problem {
  color: var(--danger);
}

.status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2) var(--space-4);
  min-height: 44px;
}

/* Folding away: the row closes and takes the gap under it along, so what is below moves up
   in one motion. 80px is taller than the row, so the fold starts at once. */
.fold-leave-active {
  overflow: hidden;
  transition:
    max-height var(--dur-base) var(--ease-in-out),
    min-height var(--dur-base) var(--ease-in-out),
    margin-bottom var(--dur-base) var(--ease-in-out),
    opacity var(--dur-base) var(--ease-in-out);
}

.fold-leave-from {
  max-height: 80px;
}

.fold-leave-to {
  max-height: 0;
  min-height: 0;
  margin-bottom: calc(-1 * var(--space-5));
  opacity: 0;
}

.what {
  flex: 1 1 320px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2) var(--space-3);
  font: var(--text-h3);
}

.accent {
  color: var(--accent);
}

.pill {
  flex: none;
  padding: 2px 10px;
  border-radius: var(--radius-pill);
  background: var(--warning-tint);
  color: var(--warning);
  font: 600 13px/18px var(--font-sans);
}

/* The banners of this step: what was said, and sometimes what to do about it. */
.banner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3) var(--space-4);
  padding: var(--space-3) var(--space-4);
  border: 1px solid;
  border-radius: var(--radius-md);
}

.banner.danger {
  border-color: var(--danger-line);
  background: var(--danger-tint);
  color: var(--ink);
}

.banner.danger svg {
  color: var(--danger);
}

.banner.info {
  border-color: var(--accent-line);
  background: var(--accent-tint);
}

.banner.info svg {
  color: var(--accent);
}

.banner.warning {
  border-color: var(--warning-line);
  background: var(--warning-tint);
}

.banner.warning svg {
  color: var(--warning);
}

.said {
  flex: 1 1 320px;
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  text-wrap: pretty;
}

.said > svg {
  margin-top: 2px;
}

.buttons {
  flex: none;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}

.banner .btn svg {
  color: inherit;
}

.previews {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: var(--space-6) var(--space-7);
}

h2 {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font: var(--text-h3);
}

h2 svg {
  color: var(--ink-2);
}

.sms {
  flex: 0 1 360px;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  min-width: 300px;
}

.half {
  position: relative;
  display: flex;
  justify-content: center;
  height: 380px;
  overflow: hidden;
}

.phone {
  flex: none;
  width: 320px;
  height: 480px;
  overflow: hidden;
  border: 8px solid var(--ink);
  border-radius: 44px;
  background: var(--surface);
}

.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-3) var(--space-5) 6px;
  font: 600 13px/18px var(--font-sans);
}

.sender {
  padding: var(--space-2) var(--space-4) 10px;
  border-bottom: 1px solid var(--line);
  font: 600 13px/18px var(--font-sans);
  letter-spacing: 0.02em;
  text-align: center;
}

.thread {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  padding: var(--space-4) 14px;
}

.bubble {
  max-width: 86%;
  padding: 10px 14px;
  border-radius: 18px 18px 18px 4px;
  background: var(--sunken);
  font: 400 15px/21px var(--font-sans);
  overflow: hidden; /* while it grows to its new height, the last line waits inside */
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  transition: box-shadow var(--dur-slow) var(--ease-out);
}

.bubble.edge {
  box-shadow: 0 0 0 2px var(--warning-fill);
}

.typing {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 41px;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: var(--radius-pill);
  background: var(--ink-3);
  animation: dots var(--dur-pulse) var(--ease-in-out) infinite;
}

@keyframes dots {
  0%,
  60%,
  100% {
    opacity: 0.35;
  }
  30% {
    opacity: 1;
  }
}

textarea.bubble {
  display: block;
  width: 100%;
  max-width: none;
  overflow: auto;
  border: 1.5px solid var(--accent);
  resize: vertical;
  background: var(--surface);
  color: var(--ink);
}

.caret {
  display: inline-block;
  width: 2px;
  height: 1.1em;
  margin-left: 1px;
  background: var(--accent);
  vertical-align: text-bottom;
  animation: blink var(--dur-caret) steps(2, start) infinite;
}

@keyframes blink {
  to {
    visibility: hidden;
  }
}

/* A refused attempt's text fades out before the next one streams in. */
.text {
  transition: opacity var(--dur-base) var(--ease-in);
}

.rejected .text {
  opacity: 0;
}

.below {
  position: absolute;
  inset: auto 0 0;
  height: 36px;
  /* The phone fades into what it stands on: the page, or the white card of "What was sent". */
  background: linear-gradient(to bottom, transparent, var(--under, var(--bg)));
}

.email {
  flex: 1 1 520px;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  min-width: 0;
}

.top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  min-height: 40px;
  margin: calc(-1 * var(--space-2)) 0;
}

.switch {
  flex: none;
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--line-strong);
  border-radius: var(--radius-md);
  background: var(--surface);
}

.switch button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 var(--space-3);
  border: 0;
  border-radius: var(--radius-item);
  background: transparent;
  color: var(--ink);
  font: 600 13px/18px var(--font-sans);
  cursor: pointer;
}

.switch button:hover {
  background: var(--bg);
}

.switch button[aria-pressed='true'] {
  background: var(--ink);
  color: var(--surface);
}

.window {
  overflow: hidden;
}

dl {
  display: flex;
  flex-direction: column;
  margin: 0;
  padding: var(--space-3) 20px;
  border-bottom: 1px solid var(--line);
}

dl div {
  display: flex;
  align-items: baseline;
  gap: var(--space-3);
  min-height: 32px;
}

dt {
  flex: 0 0 60px;
  color: var(--ink-3);
  font-size: 13px;
}

dd {
  flex: 1 1 auto;
  min-width: 0;
  margin: 0;
  overflow-wrap: anywhere;
}

.subject {
  font-weight: 600;
}

.subject .sk {
  display: inline-block;
}

.stage {
  --width: 600px;
  display: flex;
  justify-content: center;
  padding: var(--space-5);
  background: var(--sunken);
}

.stage.narrow {
  --width: 320px;
}

.sheet {
  width: 100%;
  max-width: var(--width);
  overflow: hidden;
  border-radius: var(--radius-md);
  background: var(--surface);
  transition: max-width var(--dur-slow) var(--ease-in-out);
}

.plain {
  min-height: 250px;
  padding: var(--space-5);
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.lines {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: 250px;
  padding: var(--space-5) var(--space-6);
}

.lines span {
  height: 6px;
}

.lines .sk {
  height: 14px;
}

iframe {
  display: block;
  width: 100%;
  height: 0;
  border: 0;
}

iframe.loaded {
  animation: fade var(--dur-base) var(--ease-out) backwards;
}

.compose {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: var(--space-4) 20px 20px;
}

.compose label {
  color: var(--ink-3);
  font: var(--text-caption);
}

.compose label + input + label {
  margin-top: 14px;
}

.compose input,
.compose textarea,
.ask textarea {
  display: block;
  width: 100%;
  padding: 10px var(--space-3);
  border: 1px solid var(--line-strong);
  border-radius: var(--radius-md);
  background: var(--surface);
  color: var(--ink);
}

.compose input {
  height: 44px;
  padding-block: 0;
  font-weight: 600;
}

.compose textarea {
  min-height: 220px;
  resize: vertical;
}

input:focus-visible,
textarea:focus-visible {
  border-color: var(--accent);
  outline: none;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent);
}

/* Under .previews, to win over the rules that draw each field's own border. */
.previews [aria-invalid='true'],
.previews [aria-invalid='true']:focus-visible {
  border-color: var(--danger);
}

.problem {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  font: var(--text-small);
}

.problem svg,
.how svg {
  margin-top: 2px;
}

.how {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  color: var(--ink-2);
  font: var(--text-small);
}

.actions,
.actions div,
.ask div {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3);
}

.actions,
.ask div {
  justify-content: space-between;
}

.btn[aria-expanded='true'] {
  background: var(--sunken);
}

.ask {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 20px;
}

.ask label {
  font: var(--text-h3);
}

.ask textarea {
  min-height: 72px;
  resize: vertical;
}

.ask p {
  flex: 1 1 320px;
  color: var(--ink-2);
  font: var(--text-small);
}

.count {
  color: var(--ink-2);
  font: 600 14px/20px var(--font-sans);
}

@media (prefers-reduced-motion: reduce) {
  .dot,
  .caret,
  iframe.loaded {
    animation: none;
  }
}
</style>
