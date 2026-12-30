<script setup lang="ts">
const { selected = undefined } = defineProps<{
  /** Only for a choice between several cards. */
  selected?: boolean
}>()
</script>

<!-- A whole card that can be clicked. -->
<template>
  <button
    type="button"
    :aria-pressed="selected"
    class="cursor-pointer rounded-lg border p-3 text-left transition-colors hover:border-primary"
    :class="selected ? 'border-primary bg-primary-container text-on-primary-container' : 'border-line bg-surface hover:bg-surface-soft'"
  >
    <slot />
  </button>
</template>
