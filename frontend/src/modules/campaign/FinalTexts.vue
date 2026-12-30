<script setup lang="ts">
import type { Campaign } from '@/api/types'
import Card from '@/components/atoms/Card.vue'

import EmailPreview from './EmailPreview.vue'
import SmsPreview from './SmsPreview.vue'
import { usesEmail, usesSMS } from './texts'

defineProps<{ campaign: Campaign }>()
</script>

<template>
  <Card class="flex flex-col gap-4">
    <h2 class="font-headline text-headline">Messages</h2>
    <div class="grid items-start gap-4 md:grid-cols-2">
      <div v-if="usesSMS(campaign)" class="flex flex-col gap-1">
        <h3 class="text-label text-on-surface-soft">SMS text</h3>
        <SmsPreview :text="campaign.sms" name="" />
      </div>
      <div v-if="usesEmail(campaign)" class="flex flex-col gap-1">
        <h3 class="text-label text-on-surface-soft">Email text</h3>
        <EmailPreview :subject="campaign.email_subject" :body="campaign.email_body" name="" />
      </div>
    </div>
  </Card>
</template>
