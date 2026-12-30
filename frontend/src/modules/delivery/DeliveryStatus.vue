<script setup lang="ts">
import { computed } from 'vue'

import Card from '@/components/atoms/Card.vue'
import ProgressBar from '@/components/atoms/ProgressBar.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { Progress } from './api'
import ChannelCard from './ChannelCard.vue'
import { addUp, countResults, formatCount, usedChannels } from './counts'
import ProblemTable from './ProblemTable.vue'

const { progress } = defineProps<{
  /** Null until the first answer. */
  progress: Progress | null
  lost: boolean
}>()

const channels = computed(() => usedChannels(progress?.channels ?? []))
const results = computed(() => countResults(addUp(channels.value)))
</script>

<template>
  <div class="flex flex-col gap-6">
    <Notice v-if="lost" tone="error" icon="offline" title="The delivery status can't be loaded right now">
      {{ progress ? 'These numbers may be old.' : '' }} Sending doesn't depend on this page, which keeps trying.
    </Notice>
    <p v-else-if="!progress" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Loading the delivery status…</p>

    <template v-if="progress">
      <Card class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="font-headline text-headline">Overall progress</h2>
          <p class="text-on-surface-soft tabular-nums">
            {{ formatCount(results.done) }} of {{ formatCount(results.total) }} messages ({{ results.percent }}%)
          </p>
        </div>
        <ProgressBar label="Messages with a result" :value="results.done" :max="results.total" />
      </Card>
      <div class="grid items-start gap-6 lg:grid-cols-2">
        <ChannelCard v-for="channel in channels" :key="channel.channel" :channel="channel" />
      </div>
      <ProblemTable :channels="channels" />
    </template>
  </div>
</template>
