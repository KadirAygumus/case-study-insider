import type { ListedCampaign } from './api'

/** Null when none of them is approved. */
export function lastApproved(campaigns: ListedCampaign[]): ListedCampaign | null {
  const time = ({ approved_at }: ListedCampaign) => (approved_at ? Date.parse(approved_at) : 0)
  return campaigns.filter(({ status }) => status === 'approved').sort((a, b) => time(b) - time(a))[0] ?? null
}
