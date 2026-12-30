<script setup lang="ts">
import { onMounted } from 'vue'

import Button from '@/components/atoms/Button.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'
import CampaignTable from '@/modules/campaign/CampaignTable.vue'
import { useCampaigns } from '@/modules/campaign/list'

import { addresses } from './address'
import AppHeader from './AppHeader.vue'

const { campaigns, failed, load } = useCampaigns()

onMounted(load)
</script>

<template>
  <div class="min-h-screen">
    <AppHeader page="campaigns" />
    <main class="mx-auto flex max-w-6xl flex-col gap-6 px-6 py-8">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="font-headline text-page">Campaigns</h1>
          <p class="mt-1 text-on-surface-soft">Your newest drafts and approved campaigns.</p>
        </div>
        <Button :href="addresses.composer"><Icon name="add" /> New campaign</Button>
      </div>

      <Notice v-if="failed" tone="error" icon="offline" title="Your campaigns can't be loaded">
        Nothing is lost. You can try again.
        <template #action><Button variant="danger" @click="load">Try again</Button></template>
      </Notice>
      <p v-else-if="!campaigns" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Loading your campaigns…</p>
      <p v-else-if="!campaigns.length" class="text-on-surface-soft">You haven't saved a campaign yet.</p>
      <CampaignTable v-if="campaigns?.length" :campaigns="campaigns" />
    </main>
  </div>
</template>
