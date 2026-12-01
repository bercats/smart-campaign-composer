<script setup lang="ts">
import { ref } from 'vue'
import { type Summary, createCampaign, deriveAudience, listCampaigns } from './api'

const campaigns = ref<Summary[]>([])
const brief = ref('')
const busy = ref(false)
const error = ref('')

// pageshow, not onMounted: it also fires when Back restores this page from the browser's
// memory, where the list would be old and the button still disabled.
addEventListener('pageshow', async () => {
  busy.value = false
  try {
    campaigns.value = await listCampaigns()
  } catch (e) {
    error.value = String(e)
  }
})

async function submit() {
  busy.value = true
  error.value = ''
  try {
    const campaign = await createCampaign(brief.value)
    // If deriving fails, the campaign page says why and offers it again while the campaign is a draft.
    await deriveAudience(campaign.id).catch((e) => sessionStorage.setItem('deriveError', String(e)))
    location.assign(`/campaigns/${campaign.id}`)
  } catch (e) {
    error.value = String(e)
    busy.value = false
  }
}
</script>

<template>
  <h1>Smart Campaign Composer</h1>

  <form @submit.prevent="submit">
    <p>
      <label for="brief">Brief</label><br />
      <textarea id="brief" v-model="brief" rows="4" cols="70" required></textarea>
    </p>
    <button :disabled="busy">Derive audience</button>
  </form>
  <p v-if="error" role="alert">{{ error }}</p>

  <h2>Campaigns</h2>
  <p v-if="!campaigns.length">No campaigns yet.</p>
  <ul>
    <li v-for="c in campaigns" :key="c.id">
      <a :href="`/campaigns/${c.id}`">#{{ c.id }}</a> {{ c.status }}: {{ c.brief }}
    </li>
  </ul>
</template>
