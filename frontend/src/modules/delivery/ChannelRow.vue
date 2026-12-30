<script setup lang="ts">
import { computed } from 'vue'

import Icon from '@/components/atoms/Icon.vue'
import ProgressBar from '@/components/atoms/ProgressBar.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { ChannelProgress } from './api'

const { channel } = defineProps<{ channel: ChannelProgress }>()

const name = computed(() => (channel.channel === 'sms' ? 'SMS' : 'Email'))
const waiting = computed(() => channel.messages.queued + channel.messages.sending)
const unsuccessful = computed(() => channel.messages.failed + channel.messages.skipped)
const done = computed(() => channel.messages.sent + unsuccessful.value)
const otherReasons = computed(() => unsuccessful.value - channel.problems.reduce((sum, { messages }) => sum + messages, 0))

const numbers = computed(() => [
  { label: 'sent', value: channel.messages.sent },
  { label: 'waiting', value: waiting.value },
  { label: 'failed', value: channel.messages.failed },
  { label: 'skipped', value: channel.messages.skipped },
])

const format = (count: number) => count.toLocaleString('en-US')
/** The marketer doesn't need the provider's error numbers. */
const inWords = (reason: string) => reason.replace(/status \d+: /g, '')
</script>

<template>
  <section :aria-label="name" class="flex flex-col gap-2 border-t border-line pt-4">
    <h3 class="flex items-center gap-2 text-title"><Icon :name="channel.channel" /> {{ name }}</h3>
    <ProgressBar :label="`${name} messages with a result`" :value="done" :max="done + waiting" />
    <ul class="flex flex-wrap gap-x-6 gap-y-1 text-on-surface-soft">
      <li v-for="number in numbers" :key="number.label">
        <strong class="font-semibold text-on-surface tabular-nums">{{ format(number.value) }}</strong> {{ number.label }}
      </li>
    </ul>

    <template v-if="waiting > 0">
      <Notice v-if="channel.stopped" tone="warning" icon="offline" :title="`The ${name} provider can't be reached`">
        The messages wait, and sending continues by itself.
      </Notice>
      <p v-else-if="channel.paused" class="text-small text-warning">Sending is paused, because the provider asked to wait. It continues by itself.</p>
    </template>

    <div v-if="unsuccessful > 0" class="text-small text-on-surface-soft">
      <ul class="list-disc pl-5">
        <li v-for="problem in channel.problems" :key="problem.status + problem.reason" class="wrap-anywhere">
          {{ format(problem.messages) }} {{ problem.status }}: {{ inWords(problem.reason) }}
        </li>
        <li v-if="otherReasons > 0">{{ format(otherReasons) }} for other reasons</li>
      </ul>
      <p v-if="channel.may_have_arrived > 0" class="mt-2 text-warning">
        {{ format(channel.may_have_arrived) }} of them may have arrived anyway, because the provider never gave a clear answer.
      </p>
    </div>
  </section>
</template>
