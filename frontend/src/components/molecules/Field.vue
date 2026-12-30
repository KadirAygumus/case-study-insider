<script setup lang="ts">
import { useId } from 'vue'

/** A label above and a mistake below any kind of input. The input takes the attributes from the slot. */
defineProps<{ label: string; mistake?: string }>()
const id = useId()
</script>

<template>
  <div class="flex flex-col gap-1">
    <label :for="id" class="text-label text-on-surface-soft">{{ label }}</label>
    <slot :input="{ id, 'aria-invalid': !!mistake, 'aria-describedby': mistake ? `${id}-mistake` : undefined }" />
    <p v-if="mistake" :id="`${id}-mistake`" class="text-label text-error">{{ mistake }}</p>
  </div>
</template>
