<script setup lang="ts">
import { nextTick, ref } from 'vue'
import CampaignPage from './CampaignPage.vue'
import DemoBanner from './DemoBanner.vue'
import HomePage from './HomePage.vue'
import { type Health, getHealth } from './api'

// Two routes, read once per page load: / and /campaigns/:id. Links are plain anchors,
// and nginx serves this page for both paths.
const id = location.pathname.match(/^\/campaigns\/(\d+)\/?$/)?.[1]

const health = ref<Health>()
const brief = ref('') // Home's brief box, here because a demo scenario fills it

// Without an answer the page works as it is, with no banner.
getHealth().then(
  (answer) => (health.value = answer),
  () => {},
)

async function pick(scenario: string) {
  brief.value = scenario
  await nextTick()
  document.getElementById('brief')?.focus()
}
</script>

<template>
  <div :class="{ home: !id }">
    <DemoBanner v-if="health?.llm === 'fake'" :scenarios="id ? [] : health.scenarios" @pick="pick" />
    <CampaignPage v-if="id" :id="id" />
    <HomePage v-else v-model="brief" />
  </div>
</template>

<style>
.home {
  --page: 880px;
}
</style>
