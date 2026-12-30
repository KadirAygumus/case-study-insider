<script setup lang="ts">
import { Channels } from '@/api/types'
import Select from '@/components/atoms/Select.vue'

import { channelNames } from './texts'

const channels = defineModel<Channels>({ required: true })
defineProps<{ locked: boolean }>()
const options = Channels.options.map((value) => ({ value, name: channelNames[value] }))
</script>

<template>
  <label class="flex items-center gap-2">
    <span class="text-label text-on-surface-soft">Channel</span>
    <Select v-model="channels" :options="options" :disabled="locked" />
  </label>
</template>
