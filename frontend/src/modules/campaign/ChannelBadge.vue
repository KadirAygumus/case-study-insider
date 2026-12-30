<script setup lang="ts">
import type { Channels } from '@/api/types'
import Badge from '@/components/atoms/Badge.vue'

import { channelNames } from './texts'

defineProps<{ channels: Channels }>()
</script>

<template>
  <Badge>{{ channelNames[channels] }}</Badge>
</template>
