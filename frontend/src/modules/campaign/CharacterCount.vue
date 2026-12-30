<script setup lang="ts">
import { countCharacters } from './texts'

defineProps<{ text: string; max: number }>()
</script>

<template>
  <span class="font-mono text-label text-on-surface-soft tabular-nums">{{ countCharacters(text) }} / {{ max }} characters</span>
</template>
