<script setup lang="ts">
// The handoff's icons, as their shapes: 24-unit grid, stroked in the text colour. Decorative
// always; the word next to an icon carries the meaning.
const shapes = {
  info: [
    ['circle', { cx: 12, cy: 12, r: 9 }],
    ['path', { d: 'M12 11v6M12 7.5v.01' }],
  ],
  alert: [
    ['path', { d: 'M12 3.5l9.5 16.5h-19z' }],
    ['path', { d: 'M12 10v4.5M12 17.4v.01' }],
  ],
  people: [
    ['circle', { cx: 9, cy: 8.5, r: 3.2 }],
    ['path', { d: 'M3 19c.6-3.2 3-5 6-5s5.4 1.8 6 5' }],
    ['path', { d: 'M15.5 5.6a3.2 3.2 0 010 5.8M17.5 14.4c1.9.7 3.1 2.3 3.5 4.6' }],
  ],
  draft: [['circle', { cx: 12, cy: 12, r: 8.5, 'stroke-dasharray': '3 3.2' }]],
  clock: [
    ['circle', { cx: 12, cy: 12, r: 9 }],
    ['path', { d: 'M12 7v5l3 2' }],
  ],
  plane: [['path', { d: 'M21 3L10.5 13.5M21 3l-6.5 18-4-7.5L3 9.5z' }]],
  hourglass: [['path', { d: 'M7 4h10M7 20h10M8 4v3.5c0 2 4 3 4 4.5s-4 2.5-4 4.5V20M16 4v3.5c0 2-4 3-4 4.5s4 2.5 4 4.5V20' }]],
  check: [['path', { d: 'M5 12.5l4.5 4.5L19 7.5' }]],
  stopped: [
    ['circle', { cx: 12, cy: 12, r: 9 }],
    ['path', { d: 'M5.6 5.6l12.8 12.8' }],
  ],
  minus: [['path', { d: 'M6 12h12' }]],
  cross: [['path', { d: 'M6 6l12 12M18 6L6 18' }]],
  pencil: [['path', { d: 'M4 20l1-4.5L16.5 4a2.1 2.1 0 013 3L8 18.5z' }]],
  retry: [['path', { d: 'M19.5 12a7.5 7.5 0 11-2.2-5.3M19.5 4v4h-4' }]],
  plus: [['path', { d: 'M12 5v14M5 12h14' }]],
  stop: [['rect', { x: 6.5, y: 6.5, width: 11, height: 11, rx: 1.5 }]],
  spinner: [
    ['circle', { cx: 12, cy: 12, r: 8.5, opacity: 0.3 }],
    ['path', { d: 'M12 3.5a8.5 8.5 0 018.5 8.5' }],
  ],
  sms: [['path', { d: 'M4 5.5h16v11H10l-4.5 3.5v-3.5H4z' }]],
  email: [
    ['rect', { x: 3.5, y: 5.5, width: 17, height: 13, rx: 1.5 }],
    ['path', { d: 'M4 7l8 6 8-6' }],
  ],
  more: [
    ['circle', { cx: 5, cy: 12, r: 1.7, fill: 'currentColor', stroke: 'none' }],
    ['circle', { cx: 12, cy: 12, r: 1.7, fill: 'currentColor', stroke: 'none' }],
    ['circle', { cx: 19, cy: 12, r: 1.7, fill: 'currentColor', stroke: 'none' }],
  ],
  down: [['path', { d: 'M5 9l7 7 7-7' }]],
  left: [['path', { d: 'M15 5l-7 7 7 7' }]],
  right: [['path', { d: 'M9 5l7 7-7 7' }]],
} satisfies Record<string, [string, Record<string, string | number>][]>

export type IconName = keyof typeof shapes

withDefaults(defineProps<{ name: IconName; size?: number; weight?: number }>(), { size: 16, weight: 2 })
</script>

<template>
  <svg
    aria-hidden="true"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    :stroke-width="weight"
    stroke-linecap="round"
    stroke-linejoin="round"
  >
    <component :is="tag" v-for="([tag, attrs], i) in shapes[name]" :key="i" v-bind="attrs" />
  </svg>
</template>

<style scoped>
svg {
  flex: none;
}
</style>
