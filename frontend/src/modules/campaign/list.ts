import { ref } from 'vue'

import { loadCampaigns, type ListedCampaign } from './api'

/** The newest saved campaigns. */
export function useCampaigns(read: () => Promise<ListedCampaign[]> = loadCampaigns) {
  /** Null until the first answer. */
  const campaigns = ref<ListedCampaign[] | null>(null)
  const failed = ref(false)

  async function load() {
    const answer = await read().catch(() => null)
    failed.value = answer === null
    if (answer) campaigns.value = answer
  }

  return { campaigns, failed, load }
}
