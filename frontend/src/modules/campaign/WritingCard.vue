<script setup lang="ts">
import type { Texts } from '@/api/types'
import Card from '@/components/atoms/Card.vue'
import Spinner from '@/components/atoms/Spinner.vue'

import EmailPreview from './EmailPreview.vue'
import SmsPreview from './SmsPreview.vue'

/** The messages while the AI writes them. Nothing has checked them yet, so they can't be edited. */
defineProps<{ texts: Texts }>()
</script>

<template>
  <Card aria-busy="true" class="flex flex-col gap-4">
    <div>
      <h2 class="flex items-center gap-2 text-title"><Spinner /> The AI is writing…</h2>
      <p class="text-small text-on-surface-soft">You can edit the messages when they are finished and checked.</p>
    </div>
    <div v-if="texts.sms" class="flex flex-col gap-1">
      <p class="text-label text-on-surface-soft">SMS</p>
      <SmsPreview :text="texts.sms" name="" />
    </div>
    <div v-if="texts.email_subject || texts.email_body" class="flex flex-col gap-1">
      <p class="text-label text-on-surface-soft">Email</p>
      <EmailPreview :subject="texts.email_subject" :body="texts.email_body" name="" />
    </div>
  </Card>
</template>
