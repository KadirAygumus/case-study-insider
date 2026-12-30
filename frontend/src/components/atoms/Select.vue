<script setup lang="ts" generic="Value extends string">
const selected = defineModel<Value>({ required: true })
defineProps<{ options: { value: Value; name: string }[] }>()
</script>

<template>
  <select v-model="selected" class="field-look">
    <option v-for="option in options" :key="option.value" :value="option.value">{{ option.name }}</option>
  </select>
</template>
