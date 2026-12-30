<script setup lang="ts">
import { nextTick, ref, useTemplateRef, watch } from 'vue'

import Button from '@/components/atoms/Button.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import TextArea from '@/components/atoms/TextArea.vue'
import Notice from '@/components/molecules/Notice.vue'

import type { Update } from './api'
import ChatMessage from './ChatMessage.vue'
import type { Message } from './chats'
import type { Problem } from './conversation'
import ExampleRequests from './ExampleRequests.vue'

const props = defineProps<{
  title: string
  messages: Message[]
  /** What the AI is doing, or null when it does nothing. */
  step: Update['type'] | null
  problem: Problem | null
  /** Whether there is a campaign that the next message would change. */
  hasCampaign: boolean
  /** While a saved chat is loading, because a new message could replace it. */
  locked: boolean
  /** The campaign is approved, so the chat can only be read. */
  closed: boolean
  /** While the campaign is being saved, because it would lose its chat. */
  saving: boolean
}>()
const emit = defineEmits<{ send: [text: string]; stop: []; retry: []; startOver: [] }>()

const steps = { thinking: 'Thinking…', counting: 'Counting people…', writing: 'Writing the messages…' }

const text = ref('')
const thread = useTemplateRef('thread')

function send() {
  if (!text.value.trim() || props.locked) return
  emit('send', text.value)
  text.value = ''
}

/** Enter sends and Shift+Enter starts a new line. While composing a letter, Enter only confirms it. */
function onEnter(event: KeyboardEvent) {
  if (event.shiftKey || event.isComposing) return
  event.preventDefault()
  send()
}

// Keeps the newest message in view.
watch(
  () => [props.messages.length, props.step, props.problem],
  async () => {
    await nextTick()
    thread.value?.scrollTo({ top: thread.value.scrollHeight })
  },
)
</script>

<template>
  <section aria-label="Chat" class="flex min-h-0 flex-col bg-surface-card">
    <div class="flex items-center justify-between gap-3 border-b border-line px-6 py-4">
      <div>
        <h1 class="font-headline text-headline">{{ title }}</h1>
        <p class="text-small text-on-surface-soft">Describe your campaign in plain language.</p>
      </div>
      <Button v-if="messages.length || hasCampaign" variant="secondary" :disabled="step !== null || saving" @click="emit('startOver')">Start over</Button>
    </div>

    <div ref="thread" class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-6">
      <slot name="notice" />
      <ExampleRequests v-if="!messages.length && !hasCampaign && !locked" class="my-auto" @choose="emit('send', $event)" />
      <p v-else-if="!messages.length && !locked" class="my-auto text-center text-on-surface-soft">
        {{ closed ? 'This campaign has no saved chat.' : 'This is your saved campaign. Say what to change, or edit it yourself.' }}
      </p>
      <div v-else-if="messages.length" role="log" class="flex flex-col gap-4">
        <ChatMessage v-for="(message, i) in messages" :key="i" :message="message" />
        <p v-if="step" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> {{ steps[step] }}</p>
      </div>
      <Notice v-if="problem" tone="error" icon="offline" :title="problem.message">
        {{ problem.canRetry ? 'Nothing is lost. You can try again.' : 'Please write it differently.' }}
        <template v-if="problem.canRetry" #action>
          <Button variant="danger" @click="emit('retry')">Try again</Button>
        </template>
      </Notice>
    </div>

    <p v-if="closed" class="border-t border-line p-4 text-on-surface-soft">This campaign is approved, so the chat is closed.</p>
    <form v-else class="flex items-end gap-2 border-t border-line p-4" @submit.prevent="send">
      <TextArea
        v-model="text"
        aria-label="Your message"
        :disabled="locked"
        :placeholder="messages.length || hasCampaign ? 'Answer, or say what to change…' : 'Who should get which offer?'"
        @keydown.enter="onEnter"
      />
      <Button v-if="step" variant="secondary" @click="emit('stop')"><Icon name="stop" /> Stop</Button>
      <Button type="submit" :disabled="locked || !text.trim()"><Icon name="send" /> Send</Button>
    </form>
  </section>
</template>
