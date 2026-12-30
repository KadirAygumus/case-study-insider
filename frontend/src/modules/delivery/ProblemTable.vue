<script setup lang="ts">
import { computed } from 'vue'

import Badge from '@/components/atoms/Badge.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { ChannelProgress } from './api'
import { channelName, formatCount } from './counts'

const { channels } = defineProps<{ channels: ChannelProgress[] }>()

/** The marketer doesn't need the provider's error numbers. */
const inWords = (reason: string) => reason.replace(/status \d+: /g, '')

const rows = computed(() =>
  channels.flatMap((channel) => {
    const name = channelName(channel)
    const known = channel.problems.map(({ status, reason, messages }) => ({ reason: inWords(reason), name, status, messages }))
    // The backend only names the most common reasons.
    const others = channel.messages.failed + channel.messages.skipped - known.reduce((sum, { messages }) => sum + messages, 0)
    return others > 0 ? [...known, { reason: 'Other reasons', name, status: null, messages: others }] : known
  }),
)
const total = computed(() => rows.value.reduce((sum, { messages }) => sum + messages, 0))
const mayHaveArrived = computed(() => channels.reduce((sum, channel) => sum + channel.may_have_arrived, 0))
</script>

<template>
  <section v-if="rows.length" aria-label="Failed and skipped messages" class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="font-headline text-headline">Failed and skipped messages</h2>
      <p class="text-on-surface-soft tabular-nums">{{ formatCount(total) }} in total</p>
    </div>
    <div class="overflow-x-auto rounded-lg border border-line bg-surface-card">
      <table class="w-full text-left">
        <thead class="border-b border-line bg-surface-soft text-label text-on-surface-soft">
          <tr>
            <th scope="col" class="px-4 py-3">Reason</th>
            <th scope="col" class="px-4 py-3">Channel</th>
            <th scope="col" class="px-4 py-3">Result</th>
            <th scope="col" class="px-4 py-3 text-right">Messages</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-line">
          <tr v-for="row in rows" :key="`${row.name} ${row.status} ${row.reason}`">
            <td class="min-w-48 px-4 py-3 wrap-anywhere first-letter:uppercase">{{ row.reason }}</td>
            <td class="px-4 py-3 text-on-surface-soft">{{ row.name }}</td>
            <td class="px-4 py-3">
              <Badge v-if="row.status === 'failed'" tone="error">Failed</Badge>
              <Badge v-else-if="row.status === 'skipped'">Skipped</Badge>
            </td>
            <td class="px-4 py-3 text-right tabular-nums">{{ formatCount(row.messages) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <Notice v-if="mayHaveArrived > 0" tone="warning" icon="notes" :title="`${formatCount(mayHaveArrived)} of them may have arrived anyway`">
      The provider never gave a clear answer for these messages. We don't send them again, so that nobody gets the same message twice.
    </Notice>
  </section>
</template>
