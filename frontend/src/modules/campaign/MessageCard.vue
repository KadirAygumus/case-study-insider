<script setup lang="ts">
import { computed, ref } from 'vue'

import type { Campaign } from '@/api/types'
import Button from '@/components/atoms/Button.vue'
import Card from '@/components/atoms/Card.vue'
import Icon from '@/components/atoms/Icon.vue'
import Tabs from '@/components/molecules/Tabs.vue'

import CharacterCount from './CharacterCount.vue'
import PersonalText from './PersonalText.vue'
import { maxLength } from './texts'

const { campaign } = defineProps<{ campaign: Campaign }>()

const tabs = computed(() => {
  const all = [
    { id: 'sms', name: 'SMS', icon: 'sms' },
    { id: 'email', name: 'Email', icon: 'email' },
  ] as const
  return all.filter((tab) => campaign.channels !== (tab.id === 'sms' ? 'email_only' : 'sms_only'))
})

// A change in the chat can remove the channel whose tab is open.
const chosen = ref<'sms' | 'email'>('sms')
const selected = computed({
  get: () => tabs.value.find((tab) => tab.id === chosen.value)?.id ?? tabs.value[0]!.id,
  set: (id) => (chosen.value = id),
})

const exampleName = 'Ayşe'
const asPerson = ref(false)
const name = computed(() => (asPerson.value ? exampleName : ''))
</script>

<template>
  <Card>
    <Tabs v-model="selected" label="Channel" :tabs="tabs">
      <template #action>
        <Button variant="secondary" :aria-pressed="asPerson" @click="asPerson = !asPerson">
          <Icon name="person" /> {{ asPerson ? 'Show the variable' : `Preview as ${exampleName}` }}
        </Button>
      </template>

      <div v-if="selected === 'sms'" class="flex max-w-md flex-col gap-2">
        <div class="rounded-lg border border-line bg-surface p-4">
          <p class="rounded-lg border border-line bg-surface-card p-3"><PersonalText :text="campaign.sms" :name="name" /></p>
        </div>
        <CharacterCount :text="campaign.sms" :max="maxLength.sms" />
      </div>

      <div v-else class="flex flex-col gap-2">
        <div class="rounded-lg border border-line bg-surface">
          <p class="border-b border-line p-4 text-title"><PersonalText :text="campaign.email_subject" :name="name" /></p>
          <p class="p-4"><PersonalText :text="campaign.email_body" :name="name" /></p>
        </div>
        <p class="text-small text-on-surface-soft">
          Subject: <CharacterCount :text="campaign.email_subject" :max="maxLength.emailSubject" />
        </p>
      </div>
    </Tabs>
  </Card>
</template>
