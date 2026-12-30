<script setup lang="ts">
defineProps<{ label: string; value: number; max: number }>()
</script>

<template>
  <div
    role="progressbar"
    :aria-label="label"
    :aria-valuenow="value"
    :aria-valuemax="max"
    class="h-2 overflow-hidden rounded-full bg-surface-strong"
  >
    <div class="h-full rounded-full bg-success transition-[width]" :style="{ width: `${max > 0 ? (value / max) * 100 : 0}%` }" />
  </div>
</template>
