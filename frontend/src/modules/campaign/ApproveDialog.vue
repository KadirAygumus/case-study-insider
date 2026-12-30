<script setup lang="ts">
import { computed } from 'vue'

import type { Campaign, Reach } from '@/api/types'
import Button from '@/components/atoms/Button.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Dialog from '@/components/molecules/Dialog.vue'
import Notice from '@/components/molecules/Notice.vue'

import CharacterCount from './CharacterCount.vue'
import PersonalText from './PersonalText.vue'
import { explain, type SaveProblem } from './problems'
import { countRecipients } from './recipients'
import { channelNames, maxLength, usesEmail, usesSMS } from './texts'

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
/** Who gets one of the texts. Nothing while the people are being counted. */
const receivers = (count?: number) => (count === undefined ? '' : ` · ${people(count)}`)
const people = (count: number) => (count === 1 ? '1 person' : `${count.toLocaleString('en-US')} people`)
</script>

<template>
  <Dialog title="Send this campaign?" :busy="busy" @close="emit('cancel')">
    <div class="flex flex-col gap-2">
      <h3 class="text-label text-on-surface-soft">Audience and channels</h3>
      <slot name="audience" />
      <p>{{ channelNames[campaign.channels] }}</p>
    </div>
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
      <div class="flex flex-wrap items-baseline justify-between gap-x-4">
        <h3 class="text-label text-on-surface-soft">SMS text</h3>
        <p class="text-small text-on-surface-soft tabular-nums"><CharacterCount :text="campaign.sms" :max="maxLength.sms" /> characters{{ receivers(recipients?.sms) }}</p>
      </div>
      <p class="rounded-lg border border-line bg-surface p-3"><PersonalText :text="campaign.sms" name="" /></p>
    </div>
    <div v-if="usesEmail(campaign)" class="flex flex-col gap-1">
      <div class="flex flex-wrap items-baseline justify-between gap-x-4">
        <h3 class="text-label text-on-surface-soft">Email text</h3>
        <p class="text-small text-on-surface-soft tabular-nums">Subject <CharacterCount :text="campaign.email_subject" :max="maxLength.emailSubject" />{{ receivers(recipients?.email) }}</p>
      </div>
      <div class="rounded-lg border border-line bg-surface">
        <p class="border-b border-line p-3 text-title"><PersonalText :text="campaign.email_subject" name="" /></p>
        <p class="p-3"><PersonalText :text="campaign.email_body" name="" /></p>
      </div>
    </div>

    <Notice v-if="problem" tone="error" icon="offline" :title="problem.message">{{ explain(problem) }}</Notice>
    <Notice v-else tone="warning" icon="warning" title="Sending can't be undone">
      The messages go into the queue as soon as you approve, and can't be called back.
    </Notice>

    <template #actions>
      <Button variant="secondary" :disabled="busy" @click="emit('cancel')">Cancel</Button>
      <Button :disabled="busy || !recipients?.people" @click="emit('approve')">
        <Spinner v-if="busy" /> Send to {{ recipients ? people(recipients.people) : '…' }}
      </Button>
    </template>
  </Dialog>
</template>
