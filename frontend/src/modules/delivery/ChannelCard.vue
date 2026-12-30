<script setup lang="ts">
import { computed } from 'vue'

import Badge from '@/components/atoms/Badge.vue'
import Card from '@/components/atoms/Card.vue'
import Icon from '@/components/atoms/Icon.vue'

import type { ChannelOverview } from './api'
import { channelName, countResults, formatCount } from './counts'

const { channel } = defineProps<{ channel: ChannelOverview }>()

const results = computed(() => countResults(channel.messages))
const state = computed(() => {
  if (results.value.total === 0) return 'empty'
  if (results.value.done === results.value.total) return 'finished'
  if (channel.stopped) return 'stopped'
  return channel.paused ? 'paused' : 'sending'
})

const explanations = {
  empty: 'No messages yet.',
  finished: 'Every message has a result.',
  stopped: "The provider can't be reached. The messages wait, and sending continues by itself.",
  paused: 'The provider asked to wait. Sending continues by itself.',
  sending: 'The messages are on their way.',
}

const numbers = computed(() => [
  { label: 'Waiting', value: channel.messages.queued, look: '' },
  { label: 'Sending', value: channel.messages.sending, look: '' },
  { label: 'Sent', value: channel.messages.sent, look: 'text-success' },
  { label: 'Failed', value: channel.messages.failed, look: 'text-error' },
  { label: 'Skipped', value: channel.messages.skipped, look: 'text-on-surface-soft' },
])
</script>

<template>
  <article :aria-label="channelName(channel)">
    <Card class="flex flex-col gap-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="flex items-center gap-2">
          <Icon :name="channel.channel" class="text-primary" />
          <div>
            <h2 class="font-headline text-headline">{{ channelName(channel) }}</h2>
            <p class="text-small text-on-surface-soft tabular-nums">{{ formatCount(results.total) }} messages</p>
          </div>
        </div>
        <Badge v-if="state === 'finished'" role="status" tone="success"><Icon name="check" class="size-4" /> Finished</Badge>
        <Badge v-else-if="state === 'stopped'" role="status" tone="error"><Icon name="offline" class="size-4" /> Stopped</Badge>
        <Badge v-else-if="state === 'paused'" role="status" tone="warning"><Icon name="pause" class="size-4" /> Paused</Badge>
        <Badge v-else-if="state === 'sending'" role="status" tone="success"><Icon name="send" class="size-4" /> Sending</Badge>
      </div>
      <!-- Always one line, so that a short pause doesn't move the page. -->
      <p class="text-small text-on-surface-soft">{{ explanations[state] }}</p>
      <ul class="grid grid-cols-5 gap-2 border-t border-line pt-4">
        <li v-for="number in numbers" :key="number.label">
          <p class="font-headline text-headline tabular-nums" :class="number.look">{{ formatCount(number.value) }}</p>
          <p class="text-small text-on-surface-soft">{{ number.label }}</p>
        </li>
      </ul>
    </Card>
  </article>
</template>
