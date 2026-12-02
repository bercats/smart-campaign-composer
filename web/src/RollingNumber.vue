<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { duration, num } from './format'

// A delivery number. On each update it counts from what it shows to the new value
// (design/README.md, "Delivery numbers"); it starts at its value, with no count from zero.
// Under reduced motion the token is 0ms and the number changes at once. A tab in the
// background gets no frames: the number waits, and lands on the newest value when it is back.
const props = defineProps<{ value: number }>()

const shown = ref(props.value)
let frame = 0

watch(
  () => props.value,
  (to) => {
    cancelAnimationFrame(frame)
    const from = shown.value
    const lasts = duration('--dur-count')
    if (!lasts) return void (shown.value = to)
    const start = performance.now()
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / lasts)
      shown.value = Math.round(from + (to - from) * (1 - (1 - t) ** 3))
      if (t < 1) frame = requestAnimationFrame(tick)
    }
    frame = requestAnimationFrame(tick)
  },
)

onBeforeUnmount(() => cancelAnimationFrame(frame))
</script>

<template>{{ num(shown) }}</template>
