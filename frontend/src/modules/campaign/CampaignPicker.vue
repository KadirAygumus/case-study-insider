<script setup lang="ts">
import CardButton from '@/components/atoms/CardButton.vue'

import type { ListedCampaign } from './api'
import { formatDate } from './dates'
import PersonalText from './PersonalText.vue'
import { channelNames } from './texts'

defineProps<{ campaigns: ListedCampaign[]; selected: number | null }>()
const emit = defineEmits<{ select: [id: number] }>()
</script>

<template>
  <!-- It scrolls by itself, so that the chosen campaign below stays close. -->
  <ul class="flex max-h-72 flex-col gap-2 overflow-y-auto">
    <li v-for="campaign in campaigns" :key="campaign.id">
      <CardButton :selected="campaign.id === selected" class="w-full" @click="emit('select', campaign.id)">
        <span class="flex flex-wrap items-baseline justify-between gap-x-4">
          <span class="text-title">Campaign {{ campaign.id }}</span>
          <span class="text-small">{{ channelNames[campaign.channels] }}<template v-if="campaign.approved_at"> · {{ formatDate(campaign.approved_at) }}</template></span>
        </span>
        <span class="line-clamp-1 text-small"><PersonalText :text="campaign.sms || campaign.email_subject" name="" /></span>
      </CardButton>
    </li>
  </ul>
</template>
