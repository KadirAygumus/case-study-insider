<script setup lang="ts">
const { tone = 'neutral' } = defineProps<{ tone?: 'neutral' | 'success' }>()

const looks = {
  neutral: 'border-line bg-surface-strong text-on-surface-soft',
  success: 'border-transparent bg-success-container text-on-success-container',
}
</script>

<template>
  <span class="inline-flex items-center gap-1 rounded-full border px-2 py-1 text-label" :class="looks[tone]">
    <slot />
  </span>
</template>
