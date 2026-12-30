<script setup lang="ts">
import { computed } from 'vue'

import { countCharacters } from './texts'

const { text, max } = defineProps<{ text: string; max: number }>()
const length = computed(() => countCharacters(text))
</script>

<template>
  <span class="font-mono text-label tabular-nums" :class="length > max ? 'text-error' : 'text-on-surface-soft'">{{ length }} / {{ max }}</span>
</template>
