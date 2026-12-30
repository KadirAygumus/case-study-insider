<script setup lang="ts">
const text = defineModel<string>({ required: true })
</script>

<template>
  <input v-model="text" type="text" class="field-look" />
</template>
