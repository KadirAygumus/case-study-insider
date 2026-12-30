<script setup lang="ts">
import Badge from '@/components/atoms/Badge.vue'
import Icon from '@/components/atoms/Icon.vue'
import PageHeader from '@/components/molecules/PageHeader.vue'
import AudienceCard from '@/modules/audience/AudienceCard.vue'
import AssistantNotes from '@/modules/campaign/AssistantNotes.vue'
import ChannelBadge from '@/modules/campaign/ChannelBadge.vue'
import MessageCard from '@/modules/campaign/MessageCard.vue'
import Chat from '@/modules/composer/Chat.vue'
import { useConversation } from '@/modules/composer/conversation'

const { messages, proposal, llm, busy, problem, send, retry, startOver } = useConversation()
</script>

<template>
  <div class="flex min-h-screen flex-col lg:h-screen">
    <PageHeader icon="campaign" title="Smart Campaign Composer">
      <Badge v-if="llm === 'mock'" title="Prepared answers instead of a real AI model"><Icon name="demo" /> Demo mode</Badge>
    </PageHeader>

    <main class="grid flex-1 lg:min-h-0 lg:grid-cols-[2fr_3fr]">
      <Chat
        :messages="messages"
        :busy="busy"
        :problem="problem"
        class="border-b border-line lg:border-r lg:border-b-0"
        @send="send"
        @retry="retry"
        @start-over="startOver"
      />

      <section aria-label="Campaign preview" class="overflow-y-auto p-6">
        <div v-if="proposal" class="mx-auto flex max-w-3xl flex-col gap-4">
          <AudienceCard :rule="proposal.rule" :reach="proposal.reach">
            <ChannelBadge :channels="proposal.channels" />
          </AudienceCard>
          <MessageCard :campaign="proposal" />
          <AssistantNotes v-if="proposal.notes.length" :notes="proposal.notes" />
        </div>
        <p v-else class="grid h-full place-items-center text-center text-on-surface-soft">Your campaign appears here once the AI has prepared it.</p>
      </section>
    </main>
  </div>
</template>
