import { z } from 'zod'

import { get, post, put } from '@/api/client'
import { Campaign } from '@/api/types'

export const SavedCampaign = Campaign.extend({
  id: z.number(),
  /** Goes up with every save. An edit has to name the version it is based on. */
  version: z.number(),
  status: z.enum(['draft', 'approved']),
})
export type SavedCampaign = z.infer<typeof SavedCampaign>

export type CampaignApi = {
  /**
   * Repeating it with the same key makes no second draft. The answer is then what was
   * saved the first time, which can be older than the campaign sent now.
   */
  create: (campaign: Campaign, key: string) => Promise<SavedCampaign>
  update: (id: number, version: number, campaign: Campaign) => Promise<SavedCampaign>
  load: (id: number) => Promise<SavedCampaign>
  /** Repeating it for the same version is safe: nobody gets a message twice. */
  approve: (id: number, version: number) => Promise<SavedCampaign>
}

export const campaignApi: CampaignApi = {
  create: (campaign, key) => post('/campaigns', campaign, SavedCampaign, { 'Idempotency-Key': key }),
  update: (id, version, campaign) => put(`/campaigns/${id}`, { version, ...campaign }, SavedCampaign),
  load: (id) => get(`/campaigns/${id}`, SavedCampaign),
  approve: (id, version) => post(`/campaigns/${id}/approve`, { version }, SavedCampaign),
}
