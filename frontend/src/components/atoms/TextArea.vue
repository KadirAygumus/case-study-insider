<script setup lang="ts">
const text = defineModel<string>({ required: true })
defineProps<{ rows?: number }>()
</script>

<template>
  <textarea
    v-model="text"
    :rows="rows ?? 2"
    class="field-look resize-none"
  />
</template>
