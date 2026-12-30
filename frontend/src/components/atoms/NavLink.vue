<script setup lang="ts">
defineProps<{ href: string; current: boolean }>()
</script>

<template>
  <a
    :href="href"
    :aria-current="current ? 'page' : undefined"
    class="rounded-md px-3 py-1 text-action transition-colors"
    :class="current ? 'bg-primary-container text-on-primary-container' : 'text-on-surface-soft hover:bg-surface-soft hover:text-on-surface'"
  >
    <slot />
  </a>
</template>
