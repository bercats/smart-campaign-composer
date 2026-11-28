<script setup lang="ts">
import CampaignPage from './CampaignPage.vue'
import HomePage from './HomePage.vue'

// Two routes, read once per page load: / and /campaigns/:id. Links are plain anchors,
// and nginx serves this page for both paths.
const id = location.pathname.match(/^\/campaigns\/(\d+)\/?$/)?.[1]
</script>

<template>
  <CampaignPage v-if="id" :id="id" />
  <HomePage v-else />
</template>
