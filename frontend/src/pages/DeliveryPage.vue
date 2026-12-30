<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { useLoaded } from '@/api/loaded'
import Badge from '@/components/atoms/Badge.vue'
import Button from '@/components/atoms/Button.vue'
import Card from '@/components/atoms/Card.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'
import { idFrom } from '@/modules/campaign/address'
import { loadApproved } from '@/modules/campaign/api'
import CampaignPicker from '@/modules/campaign/CampaignPicker.vue'
import { formatDate } from '@/modules/campaign/dates'
import { useOpened } from '@/modules/campaign/opened'
import { channelNames } from '@/modules/campaign/texts'
import { loadOverview, loadProgress } from '@/modules/delivery/api'
import DeliveryOverview from '@/modules/delivery/DeliveryOverview.vue'
import DeliveryStatus from '@/modules/delivery/DeliveryStatus.vue'
import { useProgress } from '@/modules/delivery/progress'

import { composerAddress, deliveryAddress } from './address'
import AppHeader from './AppHeader.vue'
import ApprovedCampaign from './ApprovedCampaign.vue'

const selected = ref(idFrom(location.href))
const { campaign, problem, ...opened } = useOpened()
const { progress, lost, follow, stop } = useProgress(loadProgress)
// Counting the messages of all campaigns is more work, so it happens less often.
const { progress: overview, lost: overviewLost, follow: followOverview } = useProgress(loadOverview, 2000)
const { answer: approved, failed: listFailed, load } = useLoaded(loadApproved)

async function select(id: number) {
  selected.value = id
  history.replaceState(null, '', deliveryAddress(id))
  stop()
  await opened.open(id)
  // The marketer has chosen another one by now.
  if (campaign.value?.id !== id || selected.value !== id) return
  if (campaign.value.status === 'approved') follow(id)
  // A draft has no delivery yet.
  else location.replace(composerAddress(id))
}

/** Without a campaign in the address, the one that was approved last is chosen. */
async function loadList() {
  await load()
  const last = approved.value?.[0]
  if (last && !selected.value) await select(last.id)
}

onMounted(() => {
  followOverview()
  void loadList()
  if (selected.value) void select(selected.value)
})
</script>

<template>
  <div class="min-h-screen">
    <AppHeader page="delivery" />
    <main class="mx-auto flex max-w-6xl flex-col gap-6 px-6 py-8">
      <div>
        <h1 class="font-headline text-page">Delivery Status</h1>
        <p class="mt-1 text-on-surface-soft">The messages of all campaigns together.</p>
      </div>
      <DeliveryOverview :overview="overview" :lost="overviewLost" />

      <Card class="flex flex-col gap-4">
        <div>
          <h2 class="font-headline text-headline">Approved campaigns</h2>
          <p class="text-small text-on-surface-soft">Choose one to see its delivery. The ones approved last come first.</p>
        </div>
        <Notice v-if="listFailed" tone="error" icon="offline" title="Your campaigns can't be loaded">
          Sending doesn't depend on this page. You can try again.
          <template #action><Button variant="danger" @click="loadList">Try again</Button></template>
        </Notice>
        <p v-else-if="!approved" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Loading your campaigns…</p>
        <p v-else-if="!approved.length" class="text-on-surface-soft">You haven't sent a campaign yet. Approve one, and you can follow its delivery here.</p>
        <CampaignPicker v-if="approved?.length" :campaigns="approved" :selected="selected" @select="select" />
      </Card>

      <section v-if="selected" :aria-label="`Campaign ${selected}`" class="flex flex-col gap-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div>
            <div class="flex items-center gap-3">
              <h2 class="font-headline text-page">Campaign {{ selected }}</h2>
              <Badge v-if="progress?.finished" role="status" tone="success"><Icon name="check" class="size-4" /> Finished</Badge>
              <Badge v-else-if="progress && !lost" role="status" tone="success"><Spinner /> Live</Badge>
            </div>
            <p v-if="campaign?.id === selected && campaign.approved_at" class="mt-1 text-on-surface-soft">
              Approved {{ formatDate(campaign.approved_at) }} · {{ channelNames[campaign.channels] }}
            </p>
          </div>
          <Button v-if="campaign?.id === selected" variant="secondary" :href="composerAddress(selected)">Open in composer</Button>
        </div>
        <Notice v-if="problem" tone="error" icon="offline" :title="problem.message">
          {{ problem.canRetry ? 'Sending doesn\'t depend on this page. You can try again.' : 'You can choose another campaign in the list.' }}
          <template v-if="problem.canRetry" #action><Button variant="danger" @click="select(selected)">Try again</Button></template>
        </Notice>
        <p v-else-if="campaign?.id !== selected || campaign.status !== 'approved'" class="flex items-center gap-2 text-on-surface-soft">
          <Spinner /> Opening the campaign…
        </p>
        <template v-else>
          <DeliveryStatus :progress="progress" :lost="lost" />
          <ApprovedCampaign :campaign="campaign" />
        </template>
      </section>
    </main>
  </div>
</template>
