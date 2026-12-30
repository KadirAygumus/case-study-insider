<script setup lang="ts">
import Badge from '@/components/atoms/Badge.vue'
import Icon from '@/components/atoms/Icon.vue'

import { linkTo } from './address'
import type { ListedCampaign } from './api'
import PersonalText from './PersonalText.vue'
import { channelNames } from './texts'

defineProps<{ campaigns: ListedCampaign[] }>()

const dates = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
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
        <tr v-for="campaign in campaigns" :key="campaign.id" class="transition-colors hover:bg-surface-soft">
          <td class="min-w-56 px-4 py-3">
            <a :href="linkTo(campaign.id)" class="text-title text-primary hover:underline">Campaign {{ campaign.id }}</a>
            <p class="line-clamp-1 text-small text-on-surface-soft">
              <PersonalText :text="campaign.sms || campaign.email_subject" name="" />
            </p>
          </td>
          <td class="min-w-32 px-4 py-3 text-on-surface-soft">{{ channelNames[campaign.channels] }}</td>
          <td class="px-4 py-3">
            <Badge v-if="campaign.status === 'approved'" tone="success"><Icon name="check" class="size-4" /> Approved</Badge>
            <Badge v-else><Icon name="notes" class="size-4" /> Draft</Badge>
          </td>
          <td class="px-4 py-3 whitespace-nowrap text-on-surface-soft tabular-nums">
            <time :datetime="campaign.created_at">{{ dates.format(new Date(campaign.created_at)) }}</time>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
