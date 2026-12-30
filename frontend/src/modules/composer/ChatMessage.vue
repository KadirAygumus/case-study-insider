<script setup lang="ts">
import type { Message } from './conversation'

defineProps<{ message: Message }>()

const marks = { stopped: ' · Stopped', failed: ' · Not answered' }
</script>

<template>
  <div class="flex flex-col gap-1" :class="message.from === 'marketer' ? 'items-end' : 'items-start'">
    <span class="text-label text-on-surface-soft">{{ message.from === 'marketer' ? 'You' : 'Assistant' }}{{ message.unanswered ? marks[message.unanswered] : '' }}</span>
    <p
      class="max-w-[88%] rounded-lg px-4 py-3 wrap-anywhere whitespace-pre-line"
      :class="message.from === 'marketer' ? 'bg-primary text-on-primary' : 'border border-line bg-surface-soft'"
    >
      {{ message.text }}
    </p>
  </div>
</template>
