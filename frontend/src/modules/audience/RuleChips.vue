<script setup lang="ts">
import type { Rule } from '@/api/types'
import Chip from '@/components/atoms/Chip.vue'

import { describeCondition } from './describe'

defineProps<{ rule: Rule }>()
</script>

<template>
  <ul class="flex flex-wrap gap-2">
    <li v-for="condition in rule.conditions" :key="describeCondition(condition)">
      <Chip>{{ describeCondition(condition) }}</Chip>
    </li>
  </ul>
</template>
