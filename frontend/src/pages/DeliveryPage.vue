<script setup lang="ts">
import { computed, onMounted } from 'vue'

import { useLoaded } from '@/api/loaded'
import Badge from '@/components/atoms/Badge.vue'
import Button from '@/components/atoms/Button.vue'
import Card from '@/components/atoms/Card.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'
import RuleChips from '@/modules/audience/RuleChips.vue'
import { idFrom } from '@/modules/campaign/address'
import { loadCampaigns } from '@/modules/campaign/api'
import { formatDate } from '@/modules/campaign/dates'
import FinalTexts from '@/modules/campaign/FinalTexts.vue'
import { lastApproved } from '@/modules/campaign/list'
import { useOpened } from '@/modules/campaign/opened'
import { channelNames } from '@/modules/campaign/texts'
import DeliveryStatus from '@/modules/delivery/DeliveryStatus.vue'
import { useProgress } from '@/modules/delivery/progress'

import { addresses, addressOf } from './address'
import AppHeader from './AppHeader.vue'

const id = idFrom(location.href)
const { campaign, problem, ...opened } = useOpened()
const { progress, lost, follow } = useProgress()
const { answer: campaigns, failed: listFailed, load } = useLoaded(loadCampaigns)

async function open() {
  if (!id) return openLast()
  await opened.open(id)
  if (campaign.value?.status === 'approved') follow(id)
  // A draft has no delivery yet.
  else if (campaign.value) location.replace(addressOf(campaign.value))
}

/** The link in the menu names no campaign. */
async function openLast() {
  await load()
  const last = lastApproved(campaigns.value ?? [])
  if (last) location.replace(addressOf(last))
}

const nothingSent = computed(() => !id && campaigns.value !== null && !lastApproved(campaigns.value))

onMounted(open)
</script>

<template>
  <div class="min-h-screen">
    <AppHeader page="delivery" />
    <main class="mx-auto flex max-w-6xl flex-col gap-6 px-6 py-8">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div class="flex items-center gap-3">
            <h1 class="font-headline text-page">{{ id ? `Campaign ${id}` : 'Delivery Status' }}</h1>
            <Badge v-if="progress?.finished" role="status" tone="success"><Icon name="check" class="size-4" /> Finished</Badge>
            <Badge v-else-if="progress && !lost" role="status" tone="success"><Spinner /> Live</Badge>
          </div>
          <p v-if="campaign?.approved_at" class="mt-1 text-on-surface-soft">
            Approved {{ formatDate(campaign.approved_at) }} · {{ channelNames[campaign.channels] }}
          </p>
        </div>
        <Button variant="secondary" :href="addresses.campaigns"><Icon name="back" /> All campaigns</Button>
      </div>

      <Notice v-if="problem" tone="error" icon="offline" :title="problem.message">
        {{ problem.canRetry ? 'Sending doesn\'t depend on this page. You can try again.' : 'You can find your campaigns in the list.' }}
        <template v-if="problem.canRetry" #action><Button variant="danger" @click="open">Try again</Button></template>
      </Notice>
      <Notice v-else-if="listFailed" tone="error" icon="offline" title="Your campaigns can't be loaded">
        Sending doesn't depend on this page. You can try again.
        <template #action><Button variant="danger" @click="open">Try again</Button></template>
      </Notice>
      <p v-else-if="nothingSent" class="text-on-surface-soft">You haven't sent a campaign yet. Approve one, and you can follow its delivery here.</p>
      <p v-else-if="campaign?.status !== 'approved'" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Opening your campaign…</p>
      <template v-else>
        <DeliveryStatus :progress="progress" :lost="lost" />
        <Card class="flex flex-col gap-4">
          <h2 class="font-headline text-headline">Audience</h2>
          <RuleChips :rule="campaign.rule" />
        </Card>
        <FinalTexts :campaign="campaign" />
      </template>
    </main>
  </div>
</template>
