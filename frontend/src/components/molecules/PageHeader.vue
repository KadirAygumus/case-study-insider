<script setup lang="ts">
import Icon, { type IconName } from '@/components/atoms/Icon.vue'
import NavLink from '@/components/atoms/NavLink.vue'

defineProps<{
  icon: IconName
  title: string
  links: { title: string; href: string; current: boolean }[]
}>()
</script>

<template>
  <header class="flex min-h-14 shrink-0 flex-wrap items-center gap-x-4 gap-y-2 border-b border-line bg-surface-card px-6 py-2">
    <div class="flex items-center gap-2">
      <Icon :name="icon" class="text-primary" />
      <span class="font-headline text-title">{{ title }}</span>
    </div>
    <slot />
    <nav aria-label="Pages" class="flex items-center gap-1">
      <NavLink v-for="link in links" :key="link.href" :href="link.href" :current="link.current">{{ link.title }}</NavLink>
    </nav>
  </header>
</template>
