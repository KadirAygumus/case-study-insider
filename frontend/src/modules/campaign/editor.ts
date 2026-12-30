import { computed, ref } from 'vue'

import { ApiError } from '@/api/client'
import { Campaign } from '@/api/types'

import { campaignApi, type CampaignApi, type SavedCampaign } from './api'
import { isRefused, type SaveProblem } from './problems'
import { findMistakes, onlyUsedTexts } from './texts'

/** What the backend has, as far as the page knows. Contents are JSON, to compare them. */
type Saved = {
  id: number
  version: number
  status: SavedCampaign['status']
  content: string
  /** An edit that was sent. It stays here when its answer got lost, because it may be saved. */
  sent?: string
}

/** The campaign on the screen, which the marketer can edit, save and approve. */
export function useEditor(api: CampaignApi = campaignApi) {
  /** Keeps the texts of a channel that isn't used, in case the marketer switches back. */
  const campaign = ref<Campaign | null>(null)
  const saved = ref<Saved | null>(null)
  const busy = ref(false)
  const problem = ref<SaveProblem | null>(null)

  // Goes up when the marketer starts over, so that an old answer is ignored.
  let session = 0
  // Stays the same until the marketer starts over, so that saving again makes no second draft.
  let key = newKey()

  /** The campaign as the backend accepts it. */
  const current = computed(() => campaign.value && onlyUsedTexts(campaign.value))
  const mistakes = computed(() => (current.value ? findMistakes(current.value) : {}))
  const id = computed(() => saved.value?.id ?? null)
  const approved = computed(() => saved.value?.status === 'approved')
  const unsaved = computed(() => current.value !== null && (JSON.stringify(current.value) !== saved.value?.content || saved.value.sent !== undefined))

  /** Shows what the AI wrote. It is still the same campaign, so saving updates it. */
  function show(proposal: Campaign) {
    campaign.value = Campaign.parse(proposal)
    problem.value = null
  }

  function edit(changes: Partial<Campaign>) {
    if (campaign.value && !approved.value) campaign.value = { ...campaign.value, ...changes }
  }

  async function save() {
    const content = current.value
    if (!content || busy.value || approved.value || Object.keys(mistakes.value).length > 0) return
    await run('save', async () => {
      const old = saved.value
      const answer = await (old ? update(old, content) : create(content))
      return () => remember(answer, content)
    })
  }

  async function create(content: Campaign) {
    const answer = await api.create(content, key)
    // An earlier save did arrive, and the marketer has edited the campaign since then.
    const isOlder = JSON.stringify(Campaign.parse(answer)) !== JSON.stringify(content)
    return isOlder ? api.update(answer.id, answer.version, content) : answer
  }

  async function update(old: Saved, content: Campaign) {
    const text = JSON.stringify(content)
    if (old.sent !== undefined) {
      const now = await api.load(old.id)
      // The edit did arrive, so it isn't a change by someone else.
      if (now.version === old.version + 1 && JSON.stringify(Campaign.parse(now)) === old.sent) {
        if (old.sent === text) return now
        old.version = now.version
        old.content = old.sent
      }
    }
    old.sent = text
    try {
      return await api.update(old.id, old.version, content)
    } catch (error) {
      if (error instanceof ApiError && isRefused(error)) old.sent = undefined
      throw error
    }
  }

  async function load(id: number) {
    if (busy.value) return
    await run('load', async () => {
      const answer = await api.load(id)
      return () => {
        campaign.value = Campaign.parse(answer)
        remember(answer, campaign.value)
      }
    })
  }

  /** Approves the version that the marketer saw, and never one with unsaved changes. */
  async function approve() {
    const old = saved.value
    const content = current.value
    if (!old || !content || busy.value || approved.value || unsaved.value) return
    await run('approve', async () => {
      const answer = await api.approve(old.id, old.version)
      return () => remember(answer, content)
    })
  }

  function startOver() {
    session++
    key = newKey()
    campaign.value = null
    saved.value = null
    problem.value = null
    busy.value = false
  }

  function remember({ id, version, status }: SavedCampaign, content: Campaign) {
    saved.value = { id, version, status, content: JSON.stringify(content) }
  }

  /** The work returns what to do with its answer, unless the marketer started over. */
  async function run(during: SaveProblem['during'], work: () => Promise<() => void>) {
    const mine = session
    busy.value = true
    problem.value = null
    try {
      const finish = await work()
      if (mine === session) finish()
    } catch (error) {
      if (mine !== session) return
      const { message, status } = error instanceof ApiError ? error : { message: 'something went wrong', status: 0 }
      problem.value = { during, message, status }
    } finally {
      if (mine === session) busy.value = false
    }
  }

  return { campaign, current, id, mistakes, approved, unsaved, busy, problem, show, edit, save, load, approve, startOver }
}

/** Not crypto.randomUUID, which browsers only allow on localhost and with HTTPS. */
function newKey(): string {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, '0')).join('')
}
