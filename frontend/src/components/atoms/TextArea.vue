<script setup lang="ts">
const text = defineModel<string>({ required: true })
defineProps<{ rows?: number }>()
</script>

<template>
  <textarea
    v-model="text"
    :rows="rows ?? 2"
    class="w-full resize-none rounded-md border border-line bg-surface px-3 py-2 text-body text-on-surface placeholder:text-on-surface-soft"
  />
</template>
