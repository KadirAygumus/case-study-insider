import { ref } from 'vue'

import { ApiError } from '@/api/client'

import { campaignApi, type SavedCampaign } from './api'

/** A saved campaign that is only shown. The editor is for one that can still change. */
export function useOpened(load: (id: number) => Promise<SavedCampaign> = campaignApi.load) {
  /** Null until it has arrived. */
  const campaign = ref<SavedCampaign | null>(null)
  const problem = ref<{ message: string; canRetry: boolean } | null>(null)

  async function open(id: number) {
    problem.value = null
    try {
      campaign.value = await load(id)
    } catch (error) {
      const { message, status } = error instanceof ApiError ? error : { message: 'something went wrong', status: 0 }
      problem.value = { message, canRetry: status !== 404 }
    }
  }

  return { campaign, problem, open }
}
