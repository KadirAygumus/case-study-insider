<script setup lang="ts">
import Notice from '@/components/molecules/Notice.vue'

defineProps<{ notes: string[] }>()
</script>

<template>
  <Notice icon="notes" title="Notes from the AI">
    <ul class="list-disc pl-4" lang="tr">
      <li v-for="note in notes" :key="note">{{ note }}</li>
    </ul>
  </Notice>
</template>
