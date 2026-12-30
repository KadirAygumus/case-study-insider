<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'

import Badge from '@/components/atoms/Badge.vue'
import Button from '@/components/atoms/Button.vue'
import Icon from '@/components/atoms/Icon.vue'
import Spinner from '@/components/atoms/Spinner.vue'
import Notice from '@/components/molecules/Notice.vue'
import AudienceCard from '@/modules/audience/AudienceCard.vue'
import { useReach } from '@/modules/audience/reach'
import RuleChips from '@/modules/audience/RuleChips.vue'
import { idFrom } from '@/modules/campaign/address'
import ApproveDialog from '@/modules/campaign/ApproveDialog.vue'
import AssistantNotes from '@/modules/campaign/AssistantNotes.vue'
import ChannelSelect from '@/modules/campaign/ChannelSelect.vue'
import { useEditor } from '@/modules/campaign/editor'
import MessageCard from '@/modules/campaign/MessageCard.vue'
import { isOutdated } from '@/modules/campaign/problems'
import SaveBar from '@/modules/campaign/SaveBar.vue'
import WritingCard from '@/modules/campaign/WritingCard.vue'
import Chat from '@/modules/composer/Chat.vue'
import { loadCampaignChat, loadChat } from '@/modules/composer/chats'
import { useConversation } from '@/modules/composer/conversation'
import { useHistory } from '@/modules/composer/history'

import { addresses, chatAddress, chatFrom, composerAddress, deliveryAddress } from './address'
import AppHeader from './AppHeader.vue'
import ApprovedCampaign from './ApprovedCampaign.vue'

const notes = ref<string[]>([])
const { reach, failed: countFailed, show: showReach, count } = useReach()
const { campaign, current, id, mistakes, approved, unsaved, busy: saving, problem: saveProblem, ...editor } = useEditor()
const { messages, llm, update, busy: composing, problem, ...chat } = useConversation({
  campaign: () => current.value,
  onProposal(proposal) {
    editor.show(proposal)
    showReach(proposal.reach)
    notes.value = proposal.notes
    // Only what the AI wrote is saved by itself. An edit can be half finished.
    void editor.save()
  },
})
const { id: chatId, problem: historyProblem, saveFailed: chatNotSaved, unsaved: chatUnsaved, ...history } = useHistory()

const title = computed(() => (id.value ? `Campaign ${id.value}` : 'New campaign'))
const growing = computed(() => (update.value?.type === 'writing' ? update.value.texts : null))
async function open(id: number) {
  await editor.load(id)
  if (!campaign.value || saveProblem.value || approved.value) return
  notes.value = []
  void count(campaign.value.rule)
}

const opening = ref(false)
/** Opens what the address names. A chat that has a campaign opens it too. */
async function openAddress() {
  const named = idFrom(location.href)
  const chatNamed = chatFrom(location.href)
  if (!named && !chatNamed) return
  opening.value = true
  // Not again after an error of the chat, because the marketer may have edited the campaign.
  if (named && !campaign.value) await open(named)
  // Without its campaign, the old chat would go on with another one.
  if (!named || campaign.value) {
    const saved = await history.open(() => (named ? loadCampaignChat(named) : loadChat(chatNamed!)))
    if (!named && saved?.campaign_id) await open(saved.campaign_id)
    if (saved && (!saved.campaign_id || campaign.value)) chat.load(saved.messages)
    else if (saved) history.startOver()
  }
  opening.value = false
}

const confirming = ref(false)
const leaving = ref(false)

/** Counts again, because the audience may have changed since the campaign was written. */
function confirm() {
  if (!campaign.value) return
  confirming.value = true
  void count(campaign.value.rule)
}

async function approve() {
  await editor.approve()
  // Any other problem is shown in the dialog, where the marketer can try again.
  if (saveProblem.value && isOutdated(saveProblem.value)) confirming.value = false
  if (approved.value && id.value) {
    leaving.value = true
    location.assign(deliveryAddress(id.value))
  }
}

function startOver() {
  chat.startOver()
  history.startOver()
  editor.startOver()
  showReach(null)
  notes.value = []
}

/** The browser asks before a link or a reload throws the marketer's work away. */
function askBeforeLeaving(event: BeforeUnloadEvent) {
  if (unsaved.value || composing.value || chatUnsaved.value) event.preventDefault()
}

onMounted(() => {
  addEventListener('beforeunload', askBeforeLeaving)
  void openAddress()
})
onUnmounted(() => removeEventListener('beforeunload', askBeforeLeaving))
watch([messages, id], () => messages.value.length && history.keep({ campaign_id: id.value, messages: messages.value }), { deep: true })
const address = computed(() => {
  if (id.value) return composerAddress(id.value)
  return messages.value.length ? chatAddress(chatId.value) : addresses.composer
})
watch(address, (address) => window.history.replaceState(null, '', address))
</script>

<template>
  <div class="flex min-h-screen flex-col lg:h-screen">
    <AppHeader page="composer">
      <Badge v-if="llm === 'mock'" title="Prepared answers instead of a real AI model"><Icon name="demo" /> Demo mode</Badge>
    </AppHeader>

    <main v-if="leaving" class="grid flex-1 place-items-center p-6 text-on-surface-soft">
      <p class="flex items-center gap-2"><Spinner /> Opening the delivery status…</p>
    </main>
    <main v-else class="grid flex-1 lg:min-h-0 lg:grid-cols-[2fr_3fr]">
      <Chat
        :title="title"
        :messages="messages"
        :step="update?.type ?? null"
        :problem="problem"
        :has-campaign="campaign !== null"
        :locked="opening || historyProblem?.canRetry === true"
        :closed="approved"
        :saving="saving"
        class="border-b border-line lg:border-r lg:border-b-0"
        @send="chat.send"
        @stop="chat.stop"
        @retry="chat.retry"
        @start-over="startOver"
      >
        <template #notice>
          <p v-if="opening" class="flex items-center gap-2 text-on-surface-soft"><Spinner /> Opening your chat…</p>
          <Notice v-else-if="historyProblem" tone="error" icon="offline" :title="historyProblem.message">
            {{ historyProblem.canRetry ? 'Your chat can\'t be opened right now.' : 'You can start a new one here.' }}
            <template v-if="historyProblem.canRetry" #action><Button variant="danger" @click="openAddress">Try again</Button></template>
          </Notice>
          <Notice v-else-if="chatNotSaved" tone="warning" icon="offline" title="This chat isn't saved right now">
            You can go on, but the newest messages may be missing when you come back.
          </Notice>
        </template>
      </Chat>

      <section aria-label="Campaign preview" class="flex min-h-0 flex-col">
        <template v-if="campaign && approved && id">
          <div class="flex-1 overflow-y-auto p-6"><ApprovedCampaign :campaign="campaign" class="mx-auto max-w-4xl" /></div>
          <footer class="flex flex-wrap items-center justify-between gap-4 border-t border-line bg-surface-card px-6 py-4">
            <p class="text-on-surface-soft">This campaign is approved, so it can't be changed anymore.</p>
            <Button :href="deliveryAddress(id)">View delivery</Button>
          </footer>
        </template>
        <template v-else-if="campaign">
          <div class="flex-1 overflow-y-auto p-6">
            <div class="mx-auto flex max-w-4xl flex-col gap-4">
              <!-- Everything is locked while the AI works, because its answer would replace what is typed. -->
              <AudienceCard :rule="campaign.rule" :reach="reach" :failed="countFailed" @count-again="count(campaign.rule)">
                <ChannelSelect :model-value="campaign.channels" :locked="composing" @update:model-value="editor.edit({ channels: $event })" />
              </AudienceCard>
              <WritingCard v-if="growing" :texts="growing" />
              <!-- Hidden and not removed, so that it remembers the open tab. -->
              <MessageCard v-show="!growing" :campaign="campaign" :mistakes="mistakes" :locked="composing" @edit="editor.edit" />
              <AssistantNotes v-if="notes.length" :notes="notes" />
            </div>
          </div>
          <SaveBar
            :mistakes="mistakes"
            :problem="confirming ? null : saveProblem"
            :saved="id !== null"
            :unsaved="unsaved"
            :busy="saving"
            :locked="composing"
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
          >
            <template #audience><RuleChips :rule="campaign.rule" /></template>
          </ApproveDialog>
        </template>
        <div v-else-if="growing" class="flex-1 overflow-y-auto p-6">
          <WritingCard :texts="growing" class="mx-auto max-w-4xl" />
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
