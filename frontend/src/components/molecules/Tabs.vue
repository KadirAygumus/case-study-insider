<script setup lang="ts" generic="Id extends string">
import { useId } from 'vue'

import Button from '@/components/atoms/Button.vue'
import Icon, { type IconName } from '@/components/atoms/Icon.vue'

const { tabs } = defineProps<{ label: string; tabs: { id: Id; name: string; icon: IconName }[] }>()
const selected = defineModel<Id>({ required: true })
const prefix = useId()

/** The arrow keys move between the tabs, as screen reader users expect. */
function move(event: KeyboardEvent, step: number) {
  const next = tabs[(tabs.findIndex((tab) => tab.id === selected.value) + step + tabs.length) % tabs.length]
  if (!next) return
  selected.value = next.id
  const list = event.currentTarget as HTMLElement
  list.querySelector<HTMLElement>(`#${CSS.escape(`${prefix}-${next.id}`)}`)?.focus()
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-line pb-3">
      <div role="tablist" :aria-label="label" class="flex gap-2" @keydown.right.prevent="move($event, 1)" @keydown.left.prevent="move($event, -1)">
        <Button
          v-for="tab in tabs"
          :id="`${prefix}-${tab.id}`"
          :key="tab.id"
          :variant="tab.id === selected ? 'selected' : 'quiet'"
          role="tab"
          :aria-selected="tab.id === selected"
          :aria-controls="`${prefix}-panel`"
          :tabindex="tab.id === selected ? 0 : -1"
          @click="selected = tab.id"
        >
          <Icon :name="tab.icon" />
          {{ tab.name }}
        </Button>
      </div>
      <slot name="action" />
    </div>
    <div :id="`${prefix}-panel`" role="tabpanel" :aria-labelledby="`${prefix}-${selected}`" class="pt-4">
      <slot />
    </div>
  </div>
</template>
