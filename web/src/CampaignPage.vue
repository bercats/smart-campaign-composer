<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import ApproveDialog from './ApproveDialog.vue'
import AudienceStep from './AudienceStep.vue'
import ConfirmDialog from './ConfirmDialog.vue'
import ContentStep from './ContentStep.vue'
import DeliveryStep from './DeliveryStep.vue'
import DropMenu from './DropMenu.vue'
import StatusLabel from './StatusLabel.vue'
import { ApiError, type Campaign, cancelCampaign, deriveAudience, getCampaign } from './api'
import { num, people } from './format'
import { stepOf, stepState, stepWords } from './steps'

// One campaign. The page is a projection of the campaign on the server: the step it shows is
// the one the status dictates, so a refresh, a second tab and a pasted link show the same thing.
const props = defineProps<{ id: string }>()

const campaign = ref<Campaign>()
const fault = ref<'not_found' | 'error'>() // shown in place of the step
const changed = ref(false) // the "changed in another tab" notice
const deriving = ref(false) // the brief is being read
const deriveError = ref<ApiError>() // why the last reading failed
const editing = ref(false) // the brief is open in the strip
const draft = ref('') // the brief in the editor
const expanded = ref(false) // the brief is shown whole
const cut = ref(false) // two lines do not hold the brief
const asking = ref<'cancel' | 'brief' | 'approve'>() // the open dialog
const cancelling = ref(false)
const writing = ref(false) // this tab asked for the messages
const streaming = ref(false) // and its generation is running
const briefText = ref<HTMLElement>()

const status = computed(() => campaign.value?.status)
const open = computed(() => status.value === 'draft' || status.value === 'audience_ready' || status.value === 'content_ready')

const step = computed(() => (campaign.value ? stepOf(campaign.value, writing.value) : 0))
const stateOf = (n: number) => stepState(n, step.value, status.value)

// From Messages the marketer can look at the audience again. The campaign stays where it is:
// the stepper still says Messages, and its two steps are the way there and back.
const back = ref(false)
const page = computed(() => (back.value ? 1 : step.value)) // the step on screen
const visits = computed(() => step.value === 2 && !streaming.value) // leaving would end a generation
watch(step, () => (back.value = false))

async function toMessages() {
  back.value = false
  await nextTick()
  document.getElementById('step-2')?.focus() // the button that was pressed is gone with the audience
}

const reach = computed(() => {
  const a = campaign.value?.audience
  return a && `${people(a.matched)} · SMS ${num(a.sms.reachable)} · Email ${num(a.email.reachable)}`
})

async function load() {
  try {
    campaign.value = await getCampaign(props.id)
    fault.value = undefined
  } catch (e) {
    fault.value = e instanceof ApiError && e.status === 404 ? 'not_found' : 'error'
  }
}

async function show() {
  await load()
  if (status.value !== 'draft' || deriving.value || editing.value) return
  // Home sends the marketer here to find the audience. A draft that is opened later starts
  // nothing by itself: its brief is open for editing.
  if (sessionStorage.getItem('derive') === props.id) {
    sessionStorage.removeItem('derive')
    derive()
  } else edit()
}

// pageshow, not onMounted: it also fires when Back restores this page from the browser's memory.
addEventListener('pageshow', show)

// A 409 carries the campaign as it is now. The notice is for a state this page did not show,
// a status or messages of another tab: an action that lost a race to this tab's own cancel
// finds the status it already has.
function adopt(current: Campaign) {
  changed.value = current.status !== status.value || current.content_version !== campaign.value?.content_version
  campaign.value = current
}

async function edit() {
  asking.value = undefined
  deriveError.value = undefined
  draft.value = campaign.value!.brief
  editing.value = true
  await nextTick()
  document.getElementById('brief-edit')?.focus()
}

// Reads the brief into an audience. With a brief, that text replaces the campaign's first.
async function derive(brief?: string) {
  draft.value = brief ?? campaign.value!.brief
  deriving.value = true
  deriveError.value = fault.value = undefined
  editing.value = false
  try {
    campaign.value = await deriveAudience(props.id, brief)
    writing.value = false // the messages, if there were any, are discarded with the old audience
    expanded.value = false // the new brief is measured again from two lines
  } catch (e) {
    if (e instanceof ApiError && e.campaign) adopt(e.campaign)
    else {
      // Nothing was saved, so edited text goes back into its editor.
      editing.value = brief !== undefined
      if (e instanceof ApiError && (e.status === 422 || e.code === 'llm_unavailable')) {
        deriveError.value = e
        // A brief that Claude could not use opens there too. An unreachable Claude says nothing about the brief.
        editing.value ||= e.code !== 'llm_unavailable'
      } else fault.value = 'error'
    }
  }
  deriving.value = false
}

async function cancel() {
  cancelling.value = true
  try {
    campaign.value = await cancelCampaign(props.id)
    editing.value = false
  } catch (e) {
    if (e instanceof ApiError && e.campaign) adopt(e.campaign)
    else fault.value = 'error'
  }
  cancelling.value = false
  asking.value = undefined
}

// Another tab is writing the messages: follow it until it has finished (docs/API.md, generation lease).
let poll: ReturnType<typeof setInterval> | undefined
watch(
  () => !!campaign.value?.generating && !streaming.value,
  (follow) => {
    clearInterval(poll)
    // An answer that was asked for before this tab cancelled can arrive after it: `open` drops it.
    if (follow) poll = setInterval(() => getCampaign(props.id).then((c) => open.value && (campaign.value = c), () => {}), 2000)
  },
)

// "Show more" appears only when two lines cut the brief.
function measure() {
  const el = briefText.value
  if (el && !expanded.value) cut.value = el.scrollHeight > el.clientHeight + 1
}
watch(() => [campaign.value?.brief, editing.value, deriving.value], measure, { flush: 'post' })
addEventListener('resize', measure)

onBeforeUnmount(() => {
  clearInterval(poll)
  removeEventListener('pageshow', show)
  removeEventListener('resize', measure)
})
</script>

<template>
  <header>
    <div class="column">
      <a class="back" href="/"><AppIcon name="left" /> Campaigns</a>

      <template v-if="fault !== 'not_found'">
        <ol class="steps" aria-label="Progress">
          <template v-for="(name, i) in ['Audience', 'Messages', 'Delivery']" :key="name">
            <li v-if="i" class="line" :class="stateOf(i)" aria-hidden="true"></li>
            <li class="step" :class="stateOf(i + 1)" :aria-current="stateOf(i + 1) === 'current' ? 'step' : undefined">
              <component
                :is="visits && i < 2 ? 'button' : 'span'"
                :id="`step-${i + 1}`"
                class="visit"
                :class="{ looking: back && !i }"
                v-bind="visits && i < 2 ? { type: 'button', 'aria-pressed': page === i + 1, onClick: () => (back = !i) } : {}"
              >
                <span class="dot">
                  <AppIcon v-if="stateOf(i + 1) === 'done'" name="check" :size="14" :weight="2.5" />
                  <AppIcon v-else-if="stateOf(i + 1) === 'stopped'" name="minus" :size="14" :weight="2.5" />
                  <template v-else>{{ i + 1 }}</template>
                </span>
                <span>
                  <span class="sr">{{ stepWords[stateOf(i + 1)] }}:</span>
                  {{ name }}
                </span>
              </component>
            </li>
          </template>
        </ol>

        <div class="right">
          <StatusLabel v-if="campaign" :status="campaign.status" />
          <span v-else-if="!fault" class="sk" style="width: 120px; height: 28px; border-radius: var(--radius-pill)"></span>
          <DropMenu v-if="open" class="more" label="More actions" :width="200">
            <template #button><AppIcon name="more" :size="18" /></template>
            <button type="button" role="menuitem" class="item cancel" @click="asking = 'cancel'"><AppIcon name="stopped" /> Cancel campaign</button>
          </DropMenu>
        </div>
      </template>
    </div>
  </header>

  <!-- The context strip: the brief, and who the campaign goes to once that is known. -->
  <section v-if="campaign" class="strip" aria-label="Brief">
    <!-- Only while the brief can still change: an approval with the editor open must not leave it on a sending campaign. -->
    <form v-if="editing && open" class="column editor" @submit.prevent="derive(draft)">
      <label for="brief-edit" class="overline">Brief</label>
      <textarea
        id="brief-edit"
        v-model="draft"
        rows="3"
        :aria-invalid="deriveError?.code === 'validation_failed'"
        :aria-describedby="deriveError?.code === 'validation_failed' ? 'brief-problem' : undefined"
      ></textarea>
      <p v-if="deriveError?.code === 'validation_failed'" id="brief-problem" class="problem" role="alert">
        <AppIcon name="alert" /> {{ deriveError.problems[0]?.message ?? deriveError.message }}
      </p>
      <div>
        <!-- A campaign with no audience yet has nothing to go back to. -->
        <button v-if="campaign.rule" type="button" class="btn small" @click="editing = false">Never mind</button>
        <button class="btn primary small" :disabled="!draft.trim()">{{ campaign.rule ? 'Find audience again' : 'Find audience' }}</button>
      </div>
    </form>

    <div v-else class="column view">
      <div class="text">
        <div class="overline">Brief</div>
        <!-- Campaign text: no lang attribute and never text-transform (item 13, cut 5). -->
        <p ref="briefText" class="brief" :class="{ clamped: !expanded }">{{ deriving ? draft : campaign.brief }}</p>
        <p v-if="reach && !deriving" class="reach tabular"><AppIcon name="people" /> {{ reach }}</p>
      </div>
      <div v-if="!deriving" class="buttons">
        <button v-if="cut" type="button" class="btn quiet small" :aria-expanded="expanded" @click="expanded = !expanded">
          {{ expanded ? 'Show less' : 'Show more' }}
        </button>
        <!-- Disabled while the messages are being written, here or in another tab: the API would refuse. -->
        <button
          v-if="open"
          type="button"
          class="btn small"
          :disabled="streaming || campaign.generating"
          @click="status === 'content_ready' ? (asking = 'brief') : edit()"
        >
          <AppIcon name="pencil" /> Edit brief
        </button>
      </div>
    </div>
  </section>
  <section v-else-if="!fault" class="strip" aria-hidden="true">
    <div class="column loading">
      <span class="sk" style="width: 44px; height: 12px"></span>
      <span class="sk" style="width: 72%; height: 14px"></span>
      <span class="sk" style="width: 38%; height: 14px"></span>
    </div>
  </section>

  <main class="column" :class="{ close: page > 1 }" :aria-busy="!campaign && !fault">
    <div v-if="changed" class="changed rise" role="status">
      <AppIcon name="info" :size="18" />
      <span>This campaign changed in another tab. Showing the latest.</span>
      <button type="button" aria-label="Dismiss" @click="changed = false"><AppIcon name="cross" /></button>
    </div>

    <!-- S1 -->
    <div v-if="fault === 'not_found'" class="card message-card">
      <AppIcon name="info" :size="22" class="quiet-icon" />
      <div>
        <h1>This campaign doesn't exist.</h1>
        <a class="go" href="/">Go to Campaigns</a>
      </div>
    </div>

    <!-- S2 -->
    <div v-else-if="fault" class="card message-card" role="alert">
      <AppIcon name="alert" :size="22" class="danger-icon" />
      <div class="wrong">
        <h1>Something went wrong on our side.</h1>
        <button type="button" class="btn primary" @click="show"><AppIcon name="retry" /> Try again</button>
      </div>
    </div>

    <!-- S4 -->
    <template v-else-if="!campaign">
      <span class="sr">Loading the campaign</span>
      <span class="sk" style="width: 340px; height: 36px; border-radius: var(--radius-item)"></span>
      <div class="loading-cards">
        <div v-for="n in 2" :key="n" class="card">
          <span class="sk" style="width: 72px; height: 18px"></span>
          <span class="sk" style="width: 180px; height: 30px"></span>
          <span class="sk" style="width: 70%; height: 14px"></span>
        </div>
      </div>
      <span class="sk" style="height: 220px; border-radius: var(--radius-lg)"></span>
    </template>

    <template v-else>
      <div v-if="status === 'cancelled'" class="notice muted" role="status">
        <AppIcon name="stopped" :size="18" class="quiet-icon" />
        <span><strong>Cancelled.</strong> Nothing was sent.</span>
      </div>

      <AudienceStep
        v-if="page === 1"
        :campaign="campaign"
        :deriving="deriving"
        :error="deriveError"
        :editing="editing"
        :back="back"
        @write="back ? toMessages() : (writing = true)"
        @edit="edit"
        @retry="derive(editing ? draft : undefined)"
      />
      <!-- Hidden, not removed, while the audience is looked at: an open editor holds unsaved text. -->
      <div v-if="step === 2" v-show="!back" class="kept">
        <ContentStep
          v-model="campaign"
          v-model:streaming="streaming"
          :start="writing"
          @adopt="adopt"
          @stop="writing = false"
          @edit-brief="edit"
          @review="asking = 'approve'"
        />
      </div>
      <DeliveryStep v-if="step === 3" v-model="campaign" />
    </template>
  </main>

  <!-- Over the Messages step, which stays visible behind it. Approved, the page becomes Delivery.
       The dialog hands a campaign over only when it is not the one it opened on, so the notice
       always shows: the page may hold that campaign already, from following another tab's rewrite. -->
  <ApproveDialog
    v-if="asking === 'approve' && campaign"
    v-model="campaign"
    @adopt="(current) => ((campaign = current), (changed = true))"
    @close="asking = undefined"
  />
  <ConfirmDialog
    v-if="asking === 'cancel'"
    title="Cancel this campaign?"
    body="Nothing has been sent. It stays in your list as cancelled."
    keep="Keep campaign"
    confirm="Cancel campaign"
    danger
    :busy="cancelling"
    @confirm="cancel"
    @close="asking = undefined"
  />
  <ConfirmDialog
    v-if="asking === 'brief'"
    title="Change the brief?"
    body="The audience will be found again and the current messages will be discarded."
    keep="Keep messages"
    confirm="Change brief"
    @confirm="edit"
    @close="asking = undefined"
  />
</template>

<style scoped>
header,
.strip {
  border-bottom: 1px solid var(--line);
  background: var(--surface);
}

header .column {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px var(--space-5);
  min-height: 64px;
  padding-block: 10px;
}

.back {
  flex: 1 1 140px;
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  min-height: 44px;
  font-weight: 600;
  text-decoration: none;
}

/* The stepper shows progress. On Messages its first two steps are also buttons: the way to
   look at the audience again, and back. */
.steps {
  display: flex;
  align-items: center;
  gap: 10px;
}

.step {
  color: var(--ink-3);
  font: 500 14px/20px var(--font-sans);
}

.visit {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

button.visit {
  padding: 0;
  border: 0;
  border-radius: var(--radius-item);
  background: none;
  color: inherit;
  cursor: pointer;
}

/* The step on screen, when it is not the one the campaign is on. */
button.visit:hover,
.visit.looking {
  color: var(--ink);
  text-decoration: underline;
  text-underline-offset: 4px;
}

/* The messages take no room while the audience is looked at, and all of the column's otherwise. */
.kept {
  display: contents;
}

.dot {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 1.5px solid var(--line-strong);
  border-radius: var(--radius-pill);
  font-size: 13px;
  font-weight: 600;
}

.step.current {
  color: var(--ink);
  font-weight: 650;
}

.step.current .dot {
  border-color: var(--ink);
  background: var(--ink);
  color: var(--surface);
}

.step.done {
  color: var(--ink-2);
}

.step.done .dot {
  border-color: var(--ink);
  color: var(--ink);
}

.step.stopped {
  font-weight: 600;
}

.line {
  width: 40px;
  border-top: 1.5px solid var(--line-strong);
}

.line.done {
  border-color: var(--ink);
}

.right {
  flex: 1 1 140px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--space-3);
}

/* :deep, because the class lands on the button inside DropMenu, past this component's scope. */
.right :deep(.more) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--ink);
  cursor: pointer;
  transition: background-color var(--dur-fast) var(--ease-out);
}

.right :deep(.more:hover),
.right :deep(.more[aria-expanded='true']) {
  background: var(--sunken);
}

.item.cancel {
  color: var(--danger);
  font-weight: 500;
}

.strip .column {
  padding-block: 14px var(--space-4);
}

.view {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: var(--space-3) var(--space-5);
}

.text {
  flex: 1 1 420px;
  min-width: 0;
}

/* The label is the app's word, so capitals are safe; campaign text is never transformed. */
.overline {
  color: var(--ink-3);
  font: var(--text-overline);
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.brief {
  max-width: 820px;
  margin-top: var(--space-1);
  color: var(--ink-2);
  text-wrap: pretty;
  white-space: pre-line;
}

.brief.clamped {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.reach {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin-top: var(--space-2);
  font: 600 14px/20px var(--font-sans);
}

.reach svg {
  color: var(--ink-2);
}

.buttons {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.editor {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.editor textarea {
  display: block;
  width: 100%;
  min-height: 92px;
  padding: 10px var(--space-3);
  border: 1px solid var(--line-strong);
  border-radius: var(--radius-md);
  resize: vertical;
  background: var(--surface);
  color: var(--ink);
}

.editor textarea:focus-visible {
  border-color: var(--accent);
  outline: none;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent);
}

.editor textarea[aria-invalid='true'] {
  border-color: var(--danger);
}

.problem {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--danger);
  font: var(--text-small);
}

.editor div {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: var(--space-2);
  padding-top: var(--space-1);
}

.strip .loading {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-block: var(--space-4) 18px;
}

main {
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
  padding-block: var(--space-6) var(--space-8);
}

/* Past the Audience step the frames set their parts closer, and their banners lower (M17). */
main.close {
  gap: var(--space-5);
}

main.close .notice {
  padding-block: var(--space-3);
}

.changed {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-height: 48px;
  padding: 6px 6px 6px var(--space-4);
  border: 1px solid var(--accent-line);
  border-radius: var(--radius-md);
  background: var(--accent-tint);
  font: var(--text-small);
}

.changed svg {
  color: var(--accent);
}

.changed span {
  flex: 1 1 auto;
}

.changed button {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: var(--radius-md);
  background: transparent;
  cursor: pointer;
}

.changed button svg {
  color: var(--ink-2);
}

.changed button:hover {
  background: var(--surface);
}

.quiet-icon {
  color: var(--ink-2);
}

.danger-icon {
  color: var(--danger);
}

.go {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  margin-top: var(--space-1);
  font-weight: 600;
}

.wrong {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--space-4);
}

.loading-cards {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-4);
}

.loading-cards .card {
  flex: 1 1 320px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 20px;
}
</style>
