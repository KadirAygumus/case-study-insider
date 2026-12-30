<script setup lang="ts">
import PersonalText from './PersonalText.vue'

defineProps<{ subject: string; body: string; name: string }>()
</script>

<template>
  <div class="rounded-lg border border-line bg-surface">
    <p class="border-b border-line p-4 text-title"><PersonalText :text="subject" :name="name" /></p>
    <p class="p-4"><PersonalText :text="body" :name="name" /></p>
  </div>
</template>
