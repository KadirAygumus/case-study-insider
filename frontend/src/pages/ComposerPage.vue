<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'

import Badge from '@/components/atoms/Badge.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'
import PageHeader from '@/components/molecules/PageHeader.vue'
import AudienceCard from '@/modules/audience/AudienceCard.vue'
import { useReach } from '@/modules/audience/reach'
import { addressWith, idFrom } from '@/modules/campaign/address'
import ApproveDialog from '@/modules/campaign/ApproveDialog.vue'
import AssistantNotes from '@/modules/campaign/AssistantNotes.vue'
import CampaignList from '@/modules/campaign/CampaignList.vue'
import ChannelSelect from '@/modules/campaign/ChannelSelect.vue'
import { useEditor } from '@/modules/campaign/editor'
import { useCampaigns } from '@/modules/campaign/list'
import MessageCard from '@/modules/campaign/MessageCard.vue'
import { isOutdated } from '@/modules/campaign/problems'
import SaveBar from '@/modules/campaign/SaveBar.vue'
import WritingCard from '@/modules/campaign/WritingCard.vue'
import Chat from '@/modules/composer/Chat.vue'
import { useConversation } from '@/modules/composer/conversation'
import DeliveryCard from '@/modules/delivery/DeliveryCard.vue'
import { useProgress } from '@/modules/delivery/progress'

const notes = ref<string[]>([])
const { reach, failed: countFailed, show: showReach, count } = useReach()
const { campaign, current, id, mistakes, approved, unsaved, busy: saving, problem: saveProblem, ...editor } = useEditor()
const { messages, llm, update, busy: composing, problem, ...chat } = useConversation({
  campaign: () => current.value,
  onProposal(proposal) {
    editor.show(proposal)
    showReach(proposal.reach)
    notes.value = proposal.notes
  },
})

const { campaigns, failed: listFailed, load: loadList } = useCampaigns()
const { progress, lost: progressLost, ...delivery } = useProgress()

const title = computed(() => (id.value ? `Campaign ${id.value}` : 'New campaign'))
const growing = computed(() => (update.value?.type === 'writing' ? update.value.texts : null))
// The AI's answer would replace whatever is typed in the meantime.
const locked = computed(() => composing.value || approved.value)

async function open(id: number) {
  await editor.load(id)
  if (!campaign.value || saveProblem.value) return
  notes.value = []
  await count(campaign.value.rule)
}

const confirming = ref(false)

/** Counts again, because the audience may have changed since the campaign was written. */
function confirm() {
  if (!campaign.value) return
  confirming.value = true
  void count(campaign.value.rule)
}

async function approve() {
  await editor.approve()
  // Any other problem is shown in the dialog, where the marketer can try again.
  if (approved.value || (saveProblem.value && isOutdated(saveProblem.value))) confirming.value = false
}

function startOver() {
  chat.startOver()
  editor.startOver()
  showReach(null)
  notes.value = []
  void loadList()
}

onMounted(() => {
  const id = idFrom(location.href)
  void (id ? open(id) : loadList())
})
// Right after the approval, and when an approved campaign is opened again.
watch(
  () => (approved.value ? id.value : null),
  (id) => (id ? delivery.follow(id) : delivery.stop()),
)
watch(id, (id) => history.replaceState(null, '', addressWith(location.href, id)))
</script>

<template>
  <div class="flex min-h-screen flex-col lg:h-screen">
    <PageHeader icon="campaign" title="Smart Campaign Composer">
      <Badge v-if="llm === 'mock'" title="Prepared answers instead of a real AI model"><Icon name="demo" /> Demo mode</Badge>
    </PageHeader>

    <main class="grid flex-1 lg:min-h-0 lg:grid-cols-[2fr_3fr]">
      <Chat
        :title="title"
        :messages="messages"
        :step="update?.type ?? null"
        :problem="problem"
        :has-campaign="campaign !== null"
        :closed="approved"
        class="border-b border-line lg:border-r lg:border-b-0"
        @send="chat.send"
        @stop="chat.stop"
        @retry="chat.retry"
        @start-over="startOver"
      />

      <section aria-label="Campaign preview" class="flex min-h-0 flex-col">
        <template v-if="campaign">
          <div class="flex-1 overflow-y-auto p-6">
            <div class="mx-auto flex max-w-4xl flex-col gap-4">
              <DeliveryCard v-if="approved" :progress="progress" :lost="progressLost" />
              <AudienceCard :rule="campaign.rule" :reach="reach" :failed="countFailed" @count-again="count(campaign.rule)">
                <ChannelSelect :model-value="campaign.channels" :locked="locked" @update:model-value="editor.edit({ channels: $event })" />
              </AudienceCard>
              <WritingCard v-if="growing" :texts="growing" />
              <!-- Hidden and not removed, so that it remembers the open tab. -->
              <MessageCard v-show="!growing" :campaign="campaign" :mistakes="mistakes" :locked="locked" @edit="editor.edit" />
              <AssistantNotes v-if="notes.length" :notes="notes" />
            </div>
          </div>
          <SaveBar
            :mistakes="mistakes"
            :problem="confirming ? null : saveProblem"
            :saved="id !== null"
            :unsaved="unsaved"
            :approved="approved"
            :busy="saving"
            :locked="locked"
            @save="editor.save"
            @approve="confirm"
            @reload="id && open(id)"
          />
          <ApproveDialog
            v-if="confirming"
            :campaign="campaign"
            :reach="reach"
            :count-failed="countFailed"
            :problem="saveProblem"
            :busy="saving"
            @approve="approve"
            @cancel="confirming = false"
            @count-again="count(campaign.rule)"
          />
        </template>
        <div v-else-if="growing" class="flex-1 overflow-y-auto p-6">
          <WritingCard :texts="growing" class="mx-auto max-w-4xl" />
        </div>
        <!-- Only before the chat starts, because opening a campaign ends the chat. -->
        <div v-else-if="!messages.length && !saving && !saveProblem && (campaigns.length || listFailed)" class="flex-1 overflow-y-auto p-6">
          <CampaignList :campaigns="campaigns" :failed="listFailed" class="mx-auto max-w-4xl" @load-again="loadList" />
        </div>
        <div v-else class="grid flex-1 place-items-center p-6 text-on-surface-soft">
          <Notice v-if="saveProblem" tone="error" icon="offline" :title="saveProblem.message">
            The campaign in the address can't be opened. You can start a new one in the chat.
          </Notice>
          <p v-else-if="saving" class="flex items-center gap-2"><Spinner /> Opening your campaign…</p>
          <p v-else class="text-center">Your campaign appears here once the AI has prepared it.</p>
        </div>
      </section>
    </main>
  </div>
</template>
