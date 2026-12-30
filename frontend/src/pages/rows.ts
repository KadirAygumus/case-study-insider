import type { ListedCampaign } from '@/modules/campaign/api'
import type { CampaignRow } from '@/modules/campaign/CampaignTable.vue'
import { channelNames } from '@/modules/campaign/texts'
import type { UnfinishedChat } from '@/modules/composer/chats'

import { chatAddress, composerAddress, deliveryAddress } from './address'

const maxRows = 20

/** The campaigns together with the requests that have none yet, the newest first. */
export function rowsOf(campaigns: ListedCampaign[], chats: UnfinishedChat[]): CampaignRow[] {
  const rows = [
    ...campaigns.map((campaign) => ({
      title: `Campaign ${campaign.id}`,
      composer: composerAddress(campaign.id),
      delivery: campaign.status === 'approved' ? deliveryAddress(campaign.id) : null,
      text: campaign.sms || campaign.email_subject,
      channels: channelNames[campaign.channels],
      status: campaign.status,
      created_at: campaign.created_at,
    })),
    ...chats.map(({ id, request, created_at }) => ({
      title: 'New request',
      composer: chatAddress(id),
      delivery: null,
      text: request,
      channels: 'Not chosen yet',
      status: 'draft' as const,
      created_at,
    })),
  ]
  // Both lists only have the newest ones, so a longer list could miss some in between.
  return rows.sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at)).slice(0, maxRows)
}
