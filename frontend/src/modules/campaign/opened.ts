import { ref } from 'vue'

import { ApiError } from '@/api/client'

import { campaignApi, type SavedCampaign } from './api'

/** A saved campaign that is only shown. The editor is for one that can still change. */
export function useOpened(load: (id: number) => Promise<SavedCampaign> = campaignApi.load) {
  /** Null until it has arrived. */
  const campaign = ref<SavedCampaign | null>(null)
  const problem = ref<{ message: string; canRetry: boolean } | null>(null)

  // The marketer can choose another campaign before this one has arrived.
  let latest = 0

  async function open(id: number) {
    const mine = ++latest
    problem.value = null
    try {
      const answer = await load(id)
      if (mine === latest) campaign.value = answer
    } catch (error) {
      if (mine !== latest) return
      const { message, status } = error instanceof ApiError ? error : { message: 'something went wrong', status: 0 }
      problem.value = { message, canRetry: status !== 404 }
    }
  }

  return { campaign, problem, open }
}
