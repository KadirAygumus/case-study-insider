<script setup lang="ts">
import PageHeader from '@/components/molecules/PageHeader.vue'

import { addresses, type Page } from './address'

defineProps<{ page: Page }>()

const titles: Record<Page, string> = { composer: 'Composer', delivery: 'Delivery Status', campaigns: 'Campaigns' }
const pages = Object.keys(titles) as Page[]
</script>

<template>
  <PageHeader
    icon="campaign"
    title="Smart Campaign Composer"
    :links="pages.map((name) => ({ title: titles[name], href: addresses[name], current: name === page }))"
  >
    <slot />
  </PageHeader>
</template>
