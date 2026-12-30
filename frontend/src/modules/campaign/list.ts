import { ref } from 'vue'

import { loadCampaigns, type ListedCampaign } from './api'

/** The saved campaigns for the start page. */
export function useCampaigns(read: () => Promise<ListedCampaign[]> = loadCampaigns) {
  const campaigns = ref<ListedCampaign[]>([])
  const failed = ref(false)

  async function load() {
    const answer = await read().catch(() => null)
    failed.value = answer === null
    if (answer) campaigns.value = answer
  }

  return { campaigns, failed, load }
}
