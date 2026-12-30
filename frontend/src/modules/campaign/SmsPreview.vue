<script setup lang="ts">
import PersonalText from './PersonalText.vue'

defineProps<{ text: string; name: string }>()
</script>

<template>
  <div class="rounded-lg border border-line bg-surface p-4">
    <p class="rounded-lg border border-line bg-surface-card p-3"><PersonalText :text="text" :name="name" /></p>
  </div>
</template>
