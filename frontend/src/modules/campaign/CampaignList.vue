<script setup lang="ts">
import Badge from '@/components/atoms/Badge.vue'
import Button from '@/components/atoms/Button.vue'
import CardButton from '@/components/atoms/CardButton.vue'
import Notice from '@/components/molecules/Notice.vue'

import { linkTo } from './address'
import type { ListedCampaign } from './api'
import PersonalText from './PersonalText.vue'

defineProps<{ campaigns: ListedCampaign[]; failed: boolean }>()
const emit = defineEmits<{ loadAgain: [] }>()

const states = { draft: 'Draft', approved: 'Approved' }
const dates = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
</script>

<template>
  <div class="flex flex-col gap-4">
    <Notice v-if="failed" tone="error" icon="offline" title="Your saved campaigns can't be loaded">
      Nothing is lost. You can try again.
      <template #action><Button variant="danger" @click="emit('loadAgain')">Try again</Button></template>
    </Notice>
    <template v-if="campaigns.length">
      <div>
        <h2 class="font-headline text-headline">Saved campaigns</h2>
        <p class="mt-1 text-on-surface-soft">Open one, or start a new one in the chat.</p>
      </div>
      <CardButton v-for="campaign in campaigns" :key="campaign.id" :href="linkTo(campaign.id)">
        <span class="flex flex-wrap items-center gap-2">
          <span class="text-title">Campaign {{ campaign.id }}</span>
          <Badge>{{ states[campaign.status] }}</Badge>
          <time :datetime="campaign.created_at" class="ml-auto text-small text-on-surface-soft">{{ dates.format(new Date(campaign.created_at)) }}</time>
        </span>
        <span class="mt-1 line-clamp-2 text-small text-on-surface-soft">
          <PersonalText :text="campaign.sms || campaign.email_subject" name="" />
        </span>
      </CardButton>
    </template>
  </div>
</template>
