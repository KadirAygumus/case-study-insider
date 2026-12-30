<script lang="ts">
export type CampaignRow = {
  title: string
  /** Where the chat and the texts are. */
  composer: string
  /** Null until it is approved. */
  delivery: string | null
  /** The start of it is shown below the title. */
  text: string
  channels: string
  status: 'draft' | 'approved'
  created_at: string
}
</script>

<script setup lang="ts">
import Badge from '@/components/atoms/Badge.vue'
import Button from '@/components/atoms/Button.vue'
import Icon from '@/components/atoms/Icon.vue'

import { formatDate } from './dates'
import PersonalText from './PersonalText.vue'

defineProps<{ rows: CampaignRow[] }>()
</script>

<template>
  <div class="overflow-x-auto rounded-lg border border-line bg-surface-card">
    <table class="w-full text-left">
      <thead class="border-b border-line bg-surface-soft text-label text-on-surface-soft">
        <tr>
          <th v-for="title in ['Campaign', 'Channels', 'Status', 'Date', 'Actions']" :key="title" scope="col" class="px-4 py-3">{{ title }}</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-line">
        <tr v-for="row in rows" :key="row.composer" class="transition-colors hover:bg-surface-soft">
          <!-- The only column that gets narrower, so that the buttons always fit. -->
          <td class="w-full max-w-0 min-w-56 px-4 py-3">
            <a :href="row.delivery ?? row.composer" class="text-title text-primary hover:underline">{{ row.title }}</a>
            <p class="line-clamp-1 text-small text-on-surface-soft">
              <PersonalText :text="row.text" name="" />
            </p>
          </td>
          <td class="min-w-32 px-4 py-3 text-on-surface-soft">{{ row.channels }}</td>
          <td class="px-4 py-3">
            <Badge v-if="row.status === 'approved'" tone="success"><Icon name="check" class="size-4" /> Approved</Badge>
            <Badge v-else><Icon name="notes" class="size-4" /> Draft</Badge>
          </td>
          <td class="px-4 py-3 whitespace-nowrap text-on-surface-soft tabular-nums">
            <time :datetime="row.created_at">{{ formatDate(row.created_at) }}</time>
          </td>
          <td class="px-4 py-3 whitespace-nowrap">
            <div class="flex gap-2">
              <Button variant="secondary" :href="row.composer" :aria-label="`Open ${row.title} in composer`">Open in composer</Button>
              <Button v-if="row.delivery" variant="secondary" :href="row.delivery" :aria-label="`View delivery of ${row.title}`">View delivery</Button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
