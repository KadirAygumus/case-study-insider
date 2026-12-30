<script setup lang="ts">
import { computed } from 'vue'

import Button from '@/components/atoms/Button.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { SaveProblem } from './editor'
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
const emit = defineEmits<{ save: []; reload: [] }>()

// Named here too, because the text can be behind the other tab.
const mistake = computed(() => Object.values(props.mistakes)[0])
const status = computed(() => {
  if (props.approved) return 'Approved'
  if (props.busy) return 'Saving…'
  if (!props.saved) return 'Not saved yet'
  return props.unsaved ? 'You have unsaved changes' : 'All changes are saved'
})
</script>

<template>
  <footer class="flex flex-col gap-3 border-t border-line bg-surface-card px-6 py-4">
    <Notice v-if="problem" tone="error" icon="offline" :title="problem.message" class="whitespace-pre-line">
      {{ problem.outdated ? 'Nothing was overwritten. Opening the latest version replaces your changes here.' : 'Your changes are still here, but not saved.' }}
      <template v-if="problem.outdated" #action>
        <Button variant="danger" :disabled="locked || busy" @click="emit('reload')">Open the latest version</Button>
      </template>
    </Notice>
    <div class="flex items-center justify-between gap-4">
      <p role="status" :class="mistake ? 'text-error' : 'text-on-surface-soft'">{{ mistake ?? status }}</p>
      <Button v-if="!approved" variant="secondary" :disabled="locked || busy || !unsaved || !!mistake" @click="emit('save')">Save draft</Button>
    </div>
  </footer>
</template>
