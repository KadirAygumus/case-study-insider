<script setup lang="ts">
import CardButton from '@/components/atoms/CardButton.vue'

import { examples } from './examples'

const emit = defineEmits<{ choose: [request: string] }>()
</script>

<template>
  <div class="flex flex-col gap-4">
    <div>
      <h2 class="font-headline text-headline">Start a new campaign</h2>
      <p class="mt-1 text-on-surface-soft">Describe who should get the message, the offer and the tone. Or try an example:</p>
    </div>
    <CardButton
      v-for="example in examples"
      :key="example.title"
      @click="emit('choose', example.request)"
    >
      <span class="block text-title">{{ example.title }}</span>
      <span class="mt-1 block text-small text-on-surface-soft" lang="tr">{{ example.request }}</span>
    </CardButton>
  </div>
</template>
