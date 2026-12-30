<script setup lang="ts">
import Icon, { type IconName } from '@/components/atoms/Icon.vue'

defineProps<{ icon: IconName; title: string }>()
</script>

<template>
  <header class="flex h-14 shrink-0 items-center gap-4 border-b border-line bg-surface-card px-6">
    <div class="flex items-center gap-2">
      <Icon :name="icon" class="text-primary" />
      <span class="font-headline text-title">{{ title }}</span>
    </div>
    <slot />
  </header>
</template>
