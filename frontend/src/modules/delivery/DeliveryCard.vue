<script setup lang="ts">
import { computed } from 'vue'

import Badge from '@/components/atoms/Badge.vue'
import Card from '@/components/atoms/Card.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { Progress } from './api'
import ChannelRow from './ChannelRow.vue'

const { progress } = defineProps<{
  /** Null until the first answer. */
  progress: Progress | null
  lost: boolean
}>()

// The backend also names a channel that this campaign doesn't use.
const channels = computed(() => progress?.channels.filter(({ messages }) => Object.values(messages).some((count) => count > 0)))
</script>

<template>
  <Card>
    <div class="flex flex-col gap-4">
      <div class="flex items-center justify-between gap-3">
        <h2 class="font-headline text-headline">Delivery</h2>
        <Badge role="status">
          <template v-if="progress?.finished">Finished</template>
          <template v-else><Spinner /> Sending</template>
        </Badge>
      </div>
      <Notice v-if="lost" tone="error" icon="offline" title="The delivery status can't be loaded right now">
        {{ progress ? 'These numbers may be old.' : '' }} Sending doesn't depend on this page, which keeps trying.
      </Notice>
      <ChannelRow v-for="channel in channels" :key="channel.channel" :channel="channel" />
    </div>
  </Card>
</template>
