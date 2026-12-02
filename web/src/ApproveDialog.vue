<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppIcon from './AppIcon.vue'
import ConfirmDialog from './ConfirmDialog.vue'
import NotApplied from './NotApplied.vue'
import { ApiError, type Campaign, approve, getCampaign } from './api'
import { num, people } from './format'

// The approval (P1 to P6): one last statement of what will happen, then one click that cannot
// be undone. It opens over the Messages step. The server decides everything: the counts are
// asked for again when the dialog opens, and what is approved is the version this page shows.
const campaign = defineModel<Campaign>({ required: true })
const emit = defineEmits<{
  adopt: [campaign: Campaign] // the campaign is no longer what this page showed: the page takes it and says so
  close: []
}>()

const id = String(campaign.value.id)
// The messages behind the dialog when it opened. The page can swap them while it is open (it
// follows another tab's rewrite), and what is approved is what was previewed: a newer version
// makes the server refuse, and the page then says that the campaign changed.
const version = campaign.value.content_version
const checking = ref(true) // P1: the counts are being asked for again
const queuing = ref(false) // P5
const failed = ref<'check' | 'send'>() // P6, and its like for the counts

const rule = computed(() => campaign.value.rule!)
const channels = computed(() => {
  const audience = campaign.value.audience!
  return [
    { name: 'SMS', icon: 'sms' as const, reach: audience.sms },
    { name: 'Email', icon: 'email' as const, reach: audience.email },
  ]
})
const total = computed(() => channels.value.reduce((sum, channel) => sum + channel.reach.reachable, 0))
const messages = computed(() => `${num(total.value)} ${total.value === 1 ? 'message' : 'messages'}`)
const nobody = computed(() => !checking.value && total.value === 0) // P4

// Until approval the audience is recounted on every answer, so the campaign read again has
// today's counts. If it is no longer the one this page shows, the page takes over.
async function check() {
  checking.value = true
  failed.value = undefined
  try {
    const now = await getCampaign(id)
    if (now.status !== 'content_ready' || now.content_version !== version) return leave(now)
    campaign.value = now
    checking.value = false
  } catch {
    failed.value = 'check'
  }
}

async function send() {
  queuing.value = true
  failed.value = undefined
  try {
    // A repeat answers 200 and adds no message, so trying again after a lost answer is safe.
    campaign.value = await approve(id, version)
    emit('close')
  } catch (e) {
    if (!(e instanceof ApiError) || !e.campaign) failed.value = 'send'
    // Everyone withdrew since the counts were read: the answer's campaign has the counts that say so.
    else if (e.code === 'audience_empty') campaign.value = e.campaign
    else leave(e.campaign)
  }
  queuing.value = false
}

function leave(current: Campaign) {
  emit('adopt', current)
  emit('close')
}

onMounted(check)
</script>

<template>
  <ConfirmDialog
    title="Send this campaign?"
    keep="Back"
    wide
    :busy="queuing"
    :disabled="nobody || (checking && !failed)"
    @confirm="failed === 'check' ? check() : send()"
    @close="emit('close')"
  >
    <div class="body">
      <!-- P4 -->
      <div v-if="nobody" class="nobody" role="alert">
        <AppIcon name="alert" :size="18" />
        <span><strong>There is nobody to send to right now.</strong> The audience has changed since these messages were written.</span>
      </div>

      <template v-else>
        <ul class="rows tabular" :aria-busy="checking">
          <li v-for="channel in channels" :key="channel.name">
            <span class="name"><AppIcon :name="channel.icon" :size="18" /> {{ channel.name }}</span>
            <span class="reach">
              <span v-if="checking" class="sk" style="width: 84px; height: 16px"></span>
              <strong v-else>{{ people(channel.reach.reachable) }}</strong>
            </span>
            <span class="rest">
              <span v-if="checking" class="sk" style="width: 190px; height: 14px"></span>
              <template v-else-if="channel.reach.no_consent">{{ num(channel.reach.no_consent) }} skipped, haven't opted in</template>
            </span>
          </li>
        </ul>
        <span v-if="checking && !failed" class="sr" role="status">Checking the audience</span>

        <div v-if="rule.conditions.length" class="who">
          <div>Going to people who</div>
          <ul>
            <li v-for="(condition, i) in rule.conditions" :key="i">{{ condition.text }}</li>
          </ul>
        </div>

        <NotApplied v-if="rule.unmapped.length && rule.conditions.length" :parts="rule.unmapped" />

        <!-- P6, and its like when the counts could not be read. -->
        <div v-if="failed" class="notice failed" role="alert">
          <AppIcon name="alert" :size="18" />
          <span v-if="failed === 'send'"><strong>We couldn't confirm that sending started.</strong> Try again; nothing is sent twice.</span>
          <span v-else><strong>We couldn't check the audience.</strong> Try again.</span>
        </div>
        <p v-else class="final"><AppIcon name="info" :size="18" /> Sending starts right away and can't be stopped.</p>
      </template>
    </div>

    <template #confirm>
      <template v-if="failed"><AppIcon name="retry" /> Try again</template>
      <template v-else-if="queuing"><AppIcon name="spinner" class="spin" /> Queuing {{ messages }}…</template>
      <template v-else-if="checking">Send <span class="sk" style="display: inline-block; width: 30px; height: 14px"></span> messages</template>
      <template v-else>Send {{ messages }}</template>
    </template>
  </ConfirmDialog>
</template>

<style scoped>
.body {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  margin-top: var(--space-4);
}

.rows {
  border-top: 1px solid var(--line);
}

.rows li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-1) var(--space-3);
  min-height: 48px;
  padding: var(--space-2) 0;
  border-bottom: 1px solid var(--line);
}

.name {
  flex: 0 0 84px;
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-weight: 600;
}

.name svg,
.final svg {
  color: var(--ink-2);
}

.reach {
  flex: 0 0 110px;
}

/* Not the `font` shorthand: it would reset the row's tabular figures. */
.rest {
  flex: 1 1 200px;
  color: var(--ink-3);
  font-size: 14px;
  line-height: 20px;
}

.who {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.who > div {
  color: var(--ink-2);
  font: 500 14px/20px var(--font-sans);
}

.who ul {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.who li {
  display: flex;
  align-items: baseline;
  gap: 10px;
}

.who li::before {
  content: '';
  flex: none;
  width: 5px;
  height: 5px;
  border-radius: var(--radius-pill);
  background: var(--ink);
  transform: translateY(-3px);
}

.final {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  font-weight: 600;
}

.final svg,
.nobody svg {
  margin-top: 2px;
}

.nobody {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
}

.nobody svg,
.failed svg {
  color: var(--danger);
}

/* Inside the dialog the frames set a notice smaller than on the page (P3, P6). */
.body .notice {
  align-items: flex-start;
  padding: var(--space-3) 14px;
  font: var(--text-small);
}

.body .notice :deep(svg) {
  margin-top: 1px;
}

.failed {
  border-color: var(--danger-line);
  background: var(--danger-tint);
}
</style>
