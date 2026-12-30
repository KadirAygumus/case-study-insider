<script setup lang="ts">
import Icon, { type IconName } from '@/components/atoms/Icon.vue'

const { tone = 'info' } = defineProps<{
  icon: IconName
  title: string
  tone?: 'info' | 'warning' | 'error'
}>()

const looks = {
  info: 'border-line bg-surface-soft text-on-surface',
  warning: 'border-warning bg-warning-container text-on-warning-container',
  error: 'border-error bg-error-container text-on-error-container',
}
</script>

<template>
  <div :role="tone === 'error' ? 'alert' : undefined" class="flex items-start gap-3 rounded-lg border p-4" :class="looks[tone]">
    <Icon :name="icon" />
    <div class="min-w-0 flex-1">
      <p class="text-title first-letter:uppercase">{{ title }}</p>
      <div class="text-small"><slot /></div>
    </div>
    <slot name="action" />
  </div>
</template>
