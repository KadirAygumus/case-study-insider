<script setup lang="ts">
import { computed } from 'vue'

import type { Reach, Rule } from '@/api/types'
import Button from '@/components/atoms/Button.vue'
import Card from '@/components/atoms/Card.vue'
import Chip from '@/components/atoms/Chip.vue'
import Notice from '@/components/molecules/Notice.vue'

import { describeCondition } from './describe'

const { rule, reach } = defineProps<{
  rule: Rule
  /** Null while the people are being counted, or when that failed. */
  reach: Reach | null
  failed: boolean
}>()
const emit = defineEmits<{ countAgain: [] }>()

const numbers = computed(() => [
  { label: 'people match', value: reach?.matched },
  { label: 'agreed to SMS', value: reach?.sms },
  { label: 'agreed to email', value: reach?.email },
  { label: 'agreed to both', value: reach?.both },
])
</script>

<template>
  <Card class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="font-headline text-headline">Audience</h2>
      <slot />
    </div>
    <ul class="flex flex-wrap gap-2">
      <li v-for="condition in rule.conditions" :key="describeCondition(condition)">
        <Chip>{{ describeCondition(condition) }}</Chip>
      </li>
    </ul>
    <Notice v-if="reach?.matched === 0" tone="warning" icon="nobody" title="Nobody matches this audience">
      Ask in the chat for more cities or a longer period.
    </Notice>
    <Notice v-if="failed" tone="warning" icon="offline" title="The people can't be counted right now">
      The campaign itself is fine.
      <template #action><Button variant="secondary" @click="emit('countAgain')">Count again</Button></template>
    </Notice>
    <ul class="flex flex-wrap gap-x-6 gap-y-2 border-t border-line pt-4 text-on-surface-soft tabular-nums">
      <li v-for="number in numbers" :key="number.label">
        <strong class="font-semibold text-on-surface">{{ number.value?.toLocaleString('en-US') ?? '–' }}</strong> {{ number.label }}
      </li>
    </ul>
  </Card>
</template>
