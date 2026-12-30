<script setup lang="ts">
import { pageFrom } from '@/pages/address'
import CampaignsPage from '@/pages/CampaignsPage.vue'
import ComposerPage from '@/pages/ComposerPage.vue'
import DeliveryPage from '@/pages/DeliveryPage.vue'

// The links load the app again, so the page never changes later.
const page = pageFrom(location.href)
</script>

<template>
  <CampaignsPage v-if="page === 'campaigns'" />
  <DeliveryPage v-else-if="page === 'delivery'" />
  <ComposerPage v-else />
</template>
