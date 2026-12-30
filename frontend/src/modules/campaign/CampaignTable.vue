<script lang="ts">
export type CampaignRow = {
  title: string
  href: string
  /** The start of it is shown below the title. */
  text: string
  channels: string
  status: 'draft' | 'approved'
  created_at: string
}
</script>

<script setup lang="ts">
import Badge from '@/components/atoms/Badge.vue'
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
          <th v-for="title in ['Campaign', 'Channels', 'Status', 'Date']" :key="title" scope="col" class="px-4 py-3">{{ title }}</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-line">
        <tr v-for="row in rows" :key="row.href" class="transition-colors hover:bg-surface-soft">
          <td class="min-w-56 px-4 py-3">
            <a :href="row.href" class="text-title text-primary hover:underline">{{ row.title }}</a>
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
        </tr>
      </tbody>
    </table>
  </div>
</template>
