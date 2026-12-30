<script setup lang="ts">
const { variant = 'primary', type = 'button' } = defineProps<{
  variant?: 'primary' | 'secondary' | 'danger' | 'quiet' | 'selected'
  type?: 'button' | 'submit'
  disabled?: boolean
}>()

const looks = {
  primary: 'border-primary bg-primary text-on-primary enabled:hover:border-primary-hover enabled:hover:bg-primary-hover',
  secondary: 'border-line bg-surface-card text-on-surface enabled:hover:bg-surface-soft',
  danger: 'border-error bg-error text-on-error enabled:hover:opacity-90',
  // For a choice between several buttons, such as tabs.
  quiet: 'border-transparent text-on-surface-soft enabled:hover:bg-surface-soft',
  selected: 'border-transparent bg-primary-container text-on-primary-container',
}
</script>

<template>
  <button
    :type="type"
    :disabled="disabled"
    class="inline-flex shrink-0 items-center justify-center gap-2 rounded-md border px-4 py-2 text-action transition-colors enabled:cursor-pointer disabled:opacity-50"
    :class="looks[variant]"
  >
    <slot />
  </button>
</template>
