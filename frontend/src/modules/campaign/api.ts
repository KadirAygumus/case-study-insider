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
  create: (campaign: Campaign) => Promise<SavedCampaign>
  update: (id: number, version: number, campaign: Campaign) => Promise<SavedCampaign>
  load: (id: number) => Promise<SavedCampaign>
  /** Repeating it for the same version is safe: nobody gets a message twice. */
  approve: (id: number, version: number) => Promise<SavedCampaign>
}

export const campaignApi: CampaignApi = {
  create: (campaign) => post('/campaigns', campaign, SavedCampaign),
  update: (id, version, campaign) => put(`/campaigns/${id}`, { version, ...campaign }, SavedCampaign),
  load: (id) => get(`/campaigns/${id}`, SavedCampaign),
  approve: (id, version) => post(`/campaigns/${id}/approve`, { version }, SavedCampaign),
}
