<script setup lang="ts">
import { onBeforeUnmount, onMounted, useId, useTemplateRef } from 'vue'

/** A window above the page. It is open as long as it exists, so show it with v-if. */
const { busy = false } = defineProps<{
  title: string
  /** Keeps it open while something can't be stopped anymore. */
  busy?: boolean
}>()
const emit = defineEmits<{ close: [] }>()

const id = useId()
const dialog = useTemplateRef('dialog')

// The browser keeps the keyboard inside, and gives the focus back when it closes.
onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => dialog.value?.close())

/** Escape */
function onCancel(event: Event) {
  event.preventDefault()
  if (!busy) emit('close')
}
</script>

<template>
  <dialog
    ref="dialog"
    :aria-labelledby="id"
    class="m-auto max-h-[90dvh] w-[calc(100%-2rem)] max-w-xl overflow-y-auto rounded-lg border border-line bg-surface-card p-6 text-on-surface backdrop:bg-backdrop"
    @cancel="onCancel"
    @close="emit('close')"
  >
    <div class="flex flex-col gap-4">
      <h2 :id="id" class="font-headline text-headline">{{ title }}</h2>
      <slot />
      <div class="flex flex-wrap justify-end gap-2"><slot name="actions" /></div>
    </div>
  </dialog>
</template>
