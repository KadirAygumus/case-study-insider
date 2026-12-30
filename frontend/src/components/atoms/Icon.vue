<script lang="ts">
// Every icon is drawn with lines on a grid of 24 by 24.
const drawings = {
  campaign: 'M3 10v4h4l9 5V5L7 10H3ZM7 14l1.5 6h3L10 15.5M19.5 9.5a4 4 0 0 1 0 5',
  demo: 'M9 3h6M10 3v6l-5.5 9.5A1.7 1.7 0 0 0 6 21h12a1.7 1.7 0 0 0 1.5-2.5L14 9V3M7.5 14h9',
  send: 'M4 12 3 4l18 8-18 8 1-8Zm0 0h8',
  stop: 'M6 6h12v12H6V6Z',
  sms: 'M4 4h16v12H9l-5 4V4ZM8 9h8M8 12h5',
  email: 'M3 5h18v14H3V5Zm0 1 9 7 9-7',
  person: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8ZM4 21a8 8 0 0 1 16 0',
  nobody: 'M10 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8ZM2 21a8 8 0 0 1 13-6.2M16 16l6 6M22 16l-6 6',
  offline: 'M3 3l18 18M7 8.5A5 5 0 0 0 7.5 19H17M10 6a6 6 0 0 1 8 5 4 4 0 0 1 2.5 6',
  warning: 'M12 4 2.5 20h19L12 4ZM12 10v4.5M12 17.2v.1',
  add: 'M12 5v14M5 12h14',
  back: 'M19 12H5M11 6l-6 6 6 6',
  pause: 'M8 5v14M16 5v14',
  check: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18ZM8 12l3 3 5-6',
  notes: 'M5 3h14v18H5V3ZM8.5 9l1.5 1.5L13 7.5M8.5 15h7',
}

export type IconName = keyof typeof drawings
</script>

<script setup lang="ts">
defineProps<{ name: IconName }>()
</script>

<template>
  <svg
    viewBox="0 0 24 24"
    class="size-5 shrink-0"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path :d="drawings[name]" />
  </svg>
</template>
