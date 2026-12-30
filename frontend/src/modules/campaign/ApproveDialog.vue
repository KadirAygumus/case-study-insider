<script setup lang="ts">
import { computed } from 'vue'

import type { Campaign, Reach } from '@/api/types'
import Button from '@/components/atoms/Button.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Dialog from '@/components/molecules/Dialog.vue'
import Notice from '@/components/molecules/Notice.vue'

import PersonalText from './PersonalText.vue'
import { explain, type SaveProblem } from './problems'
import { countRecipients } from './recipients'
import { usesEmail, usesSMS } from './texts'

const { campaign, reach } = defineProps<{
  campaign: Campaign
  /** Null while the people are being counted, or when that failed. */
  reach: Reach | null
  countFailed: boolean
  problem: SaveProblem | null
  busy: boolean
}>()
const emit = defineEmits<{ approve: []; cancel: []; countAgain: [] }>()

const recipients = computed(() => reach && countRecipients(campaign.channels, reach))
const numbers = computed(() => [
  { label: 'SMS', value: recipients.value?.sms },
  { label: 'Emails', value: recipients.value?.email },
  { label: 'People in total', value: recipients.value?.people },
])
const people = (count: number) => (count === 1 ? '1 person' : `${count.toLocaleString('en-US')} people`)
</script>

<template>
  <Dialog title="Send this campaign?" :busy="busy" @close="emit('cancel')">
    <ul class="grid grid-cols-3 gap-2">
      <li v-for="number in numbers" :key="number.label" class="rounded-lg border border-line bg-surface p-3 text-center">
        <p class="font-headline text-headline tabular-nums">{{ number.value?.toLocaleString('en-US') ?? '–' }}</p>
        <p class="text-small text-on-surface-soft">{{ number.label }}</p>
      </li>
    </ul>

    <Notice v-if="countFailed" tone="error" icon="offline" title="The people can't be counted right now">
      You can approve the campaign once you see who gets it.
      <template #action><Button variant="secondary" @click="emit('countAgain')">Count again</Button></template>
    </Notice>
    <p v-else-if="!recipients" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Counting the people…</p>
    <Notice v-else-if="recipients.people === 0" tone="warning" icon="nobody" title="Nobody can get this campaign">
      Nobody in this audience has agreed to the channel you chose.
    </Notice>
    <p v-else-if="recipients.skipped > 0" class="text-on-surface-soft">
      {{ people(recipients.skipped) }} in this audience won't get anything, because they haven't agreed to the channel you chose.
    </p>

    <div v-if="usesSMS(campaign)" class="flex flex-col gap-1">
      <h3 class="text-label text-on-surface-soft">SMS text</h3>
      <p class="rounded-lg border border-line bg-surface p-3"><PersonalText :text="campaign.sms" name="" /></p>
    </div>
    <div v-if="usesEmail(campaign)" class="flex flex-col gap-1">
      <h3 class="text-label text-on-surface-soft">Email text</h3>
      <div class="rounded-lg border border-line bg-surface">
        <p class="border-b border-line p-3 text-title"><PersonalText :text="campaign.email_subject" name="" /></p>
        <p class="p-3"><PersonalText :text="campaign.email_body" name="" /></p>
      </div>
    </div>

    <Notice v-if="problem" tone="error" icon="offline" :title="problem.message">{{ explain(problem) }}</Notice>
    <p v-else class="font-semibold">Sending can't be undone.</p>

    <template #actions>
      <Button variant="secondary" :disabled="busy" @click="emit('cancel')">Cancel</Button>
      <Button :disabled="busy || !recipients?.people" @click="emit('approve')">
        <Spinner v-if="busy" /> Send to {{ recipients ? people(recipients.people) : '…' }}
      </Button>
    </template>
  </Dialog>
</template>
