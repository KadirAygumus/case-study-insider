<script setup lang="ts">
import type { Campaign } from '@/api/types'
import Card from '@/components/atoms/Card.vue'
import RuleChips from '@/modules/audience/RuleChips.vue'
import FinalTexts from '@/modules/campaign/FinalTexts.vue'

defineProps<{ campaign: Campaign }>()
</script>

<!-- What was sent, and to whom. It can't change anymore. -->
<template>
  <div class="flex flex-col gap-6">
    <Card class="flex flex-col gap-4">
      <h2 class="font-headline text-headline">Audience</h2>
      <RuleChips :rule="campaign.rule" />
    </Card>
    <FinalTexts :campaign="campaign" />
  </div>
</template>
