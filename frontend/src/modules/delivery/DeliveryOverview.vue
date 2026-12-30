<script setup lang="ts">
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { Overview } from './api'
import ChannelCard from './ChannelCard.vue'

defineProps<{
  /** Null until the first answer. */
  overview: Overview | null
  lost: boolean
}>()
</script>

<template>
  <section aria-label="All campaigns" class="flex flex-col gap-4">
    <Notice v-if="lost" tone="error" icon="offline" title="The totals can't be loaded right now">
      {{ overview ? 'These numbers may be old.' : '' }} Sending doesn't depend on this page, which keeps trying.
    </Notice>
    <p v-else-if="!overview" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Loading the totals…</p>
    <div v-if="overview" class="grid items-start gap-6 lg:grid-cols-2">
      <ChannelCard v-for="channel in overview.channels" :key="channel.channel" :channel="channel" />
    </div>
  </section>
</template>
