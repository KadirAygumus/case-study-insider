<script setup lang="ts">
import { computed, ref } from 'vue'

import type { Campaign } from '@/api/types'
import Button from '@/components/atoms/Button.vue'
import Card from '@/components/atoms/Card.vue'
import Icon from '@/components/atoms/Icon.vue'
import TextArea from '@/components/atoms/TextArea.vue'
import TextInput from '@/components/atoms/TextInput.vue'
import Field from '@/components/molecules/Field.vue'
import Tabs from '@/components/molecules/Tabs.vue'

import CharacterCount from './CharacterCount.vue'
import PersonalText from './PersonalText.vue'
import { maxLength, usesEmail, usesSMS, type Mistakes } from './texts'

const { campaign } = defineProps<{ campaign: Campaign; mistakes: Mistakes; locked: boolean }>()
const emit = defineEmits<{ edit: [changes: Partial<Campaign>] }>()

const tabs = computed(() => {
  const all = [
    { id: 'sms', name: 'SMS', icon: 'sms' },
    { id: 'email', name: 'Email', icon: 'email' },
  ] as const
  return all.filter((tab) => (tab.id === 'sms' ? usesSMS(campaign) : usesEmail(campaign)))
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

      <div v-if="selected === 'sms'" class="grid items-start gap-4 md:grid-cols-2">
        <Field v-slot="{ input }" label="SMS text" :mistake="mistakes.sms">
          <TextArea v-bind="input" :model-value="campaign.sms" :rows="5" :disabled="locked" lang="tr" @update:model-value="emit('edit', { sms: $event })" />
          <CharacterCount :text="campaign.sms" :max="maxLength.sms" />
        </Field>
        <div class="flex flex-col gap-1">
          <p class="text-label text-on-surface-soft">Preview</p>
          <div class="rounded-lg border border-line bg-surface p-4">
            <p class="rounded-lg border border-line bg-surface-card p-3"><PersonalText :text="campaign.sms" :name="name" /></p>
          </div>
        </div>
      </div>

      <div v-else class="grid items-start gap-4 md:grid-cols-2">
        <div class="flex flex-col gap-4">
          <Field v-slot="{ input }" label="Email subject" :mistake="mistakes.email_subject">
            <TextInput v-bind="input" :model-value="campaign.email_subject" :disabled="locked" lang="tr" @update:model-value="emit('edit', { email_subject: $event })" />
            <CharacterCount :text="campaign.email_subject" :max="maxLength.emailSubject" />
          </Field>
          <Field v-slot="{ input }" label="Email text" :mistake="mistakes.email_body">
            <TextArea v-bind="input" :model-value="campaign.email_body" :rows="8" :disabled="locked" lang="tr" @update:model-value="emit('edit', { email_body: $event })" />
          </Field>
        </div>
        <div class="flex flex-col gap-1">
          <p class="text-label text-on-surface-soft">Preview</p>
          <div class="rounded-lg border border-line bg-surface">
            <p class="border-b border-line p-4 text-title"><PersonalText :text="campaign.email_subject" :name="name" /></p>
            <p class="p-4"><PersonalText :text="campaign.email_body" :name="name" /></p>
          </div>
        </div>
      </div>
    </Tabs>
  </Card>
</template>
