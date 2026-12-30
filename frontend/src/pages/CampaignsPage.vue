<script setup lang="ts">
import { onMounted } from 'vue'

import { useLoaded } from '@/api/loaded'
import Button from '@/components/atoms/Button.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'
import { loadCampaigns } from '@/modules/campaign/api'
import CampaignTable from '@/modules/campaign/CampaignTable.vue'
import { loadUnfinishedChats } from '@/modules/composer/chats'

import { addresses } from './address'
import AppHeader from './AppHeader.vue'
import { rowsOf } from './rows'

const { answer: rows, failed, load } = useLoaded(async () => rowsOf(...(await Promise.all([loadCampaigns(), loadUnfinishedChats()]))))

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
      <p v-else-if="!rows" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Loading your campaigns…</p>
      <p v-else-if="!rows.length" class="text-on-surface-soft">You haven't started a campaign yet.</p>
      <CampaignTable v-if="rows?.length" :rows="rows" />
    </main>
  </div>
</template>
