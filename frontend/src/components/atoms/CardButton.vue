<script setup lang="ts">
/** With an address it is a link. */
defineProps<{ href?: string }>()
</script>

<!-- A whole card that can be clicked. -->
<template>
  <component
    :is="href ? 'a' : 'button'"
    :href="href"
    :type="href ? undefined : 'button'"
    class="block cursor-pointer rounded-lg border border-line bg-surface p-3 text-left transition-colors hover:border-primary hover:bg-surface-soft"
  >
    <slot />
  </component>
</template>
