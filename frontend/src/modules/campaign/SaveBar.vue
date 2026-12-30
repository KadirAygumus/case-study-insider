<script setup lang="ts">
import { computed } from 'vue'

import Button from '@/components/atoms/Button.vue'
import Notice from '@/components/molecules/Notice.vue'

import { explain, isOutdated, type SaveProblem } from './problems'
import type { Mistakes } from './texts'

const props = defineProps<{
  mistakes: Mistakes
  problem: SaveProblem | null
  saved: boolean
  unsaved: boolean
  approved: boolean
  busy: boolean
  /** While the AI changes the campaign. */
  locked: boolean
}>()
const emit = defineEmits<{ save: []; approve: []; reload: [] }>()

// Named here too, because the text can be behind the other tab.
const mistake = computed(() => Object.values(props.mistakes)[0])
const status = computed(() => {
  if (props.approved) return 'Approved. Sending has started.'
  if (props.busy) return 'Saving…'
  if (!props.saved) return 'Not saved yet. Save it before you approve it.'
  return props.unsaved ? 'You have unsaved changes. Save them before you approve.' : 'All changes are saved'
})
</script>

<template>
  <footer class="flex flex-col gap-3 border-t border-line bg-surface-card px-6 py-4">
    <Notice v-if="problem" tone="error" icon="offline" :title="problem.message" class="whitespace-pre-line">
      {{ explain(problem) }}
      <template v-if="isOutdated(problem)" #action>
        <Button variant="danger" :disabled="locked || busy" @click="emit('reload')">Open the latest version</Button>
      </template>
    </Notice>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <p role="status" :class="mistake ? 'text-error' : 'text-on-surface-soft'">{{ mistake ?? status }}</p>
      <div v-if="!approved" class="flex gap-2">
        <Button variant="secondary" :disabled="locked || busy || !unsaved || !!mistake" @click="emit('save')">Save draft</Button>
        <Button :disabled="locked || busy || !saved || unsaved" @click="emit('approve')">Approve and send</Button>
      </div>
    </div>
  </footer>
</template>
