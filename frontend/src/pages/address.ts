import type { SavedCampaign } from '@/modules/campaign/api'

// Which page an address opens. A few pages don't need a library for this.

/** The pages in the menu. */
export const addresses = { composer: '/', delivery: '/?page=delivery', campaigns: '/?page=campaigns' }
export type Page = keyof typeof addresses

export function pageFrom(address: string): Page {
  const page = new URL(address).searchParams.get('page')
  return page === 'delivery' || page === 'campaigns' ? page : 'composer'
}

/** An approved campaign can't be changed, so it opens on its delivery page. */
export const addressOf = ({ id, status }: Pick<SavedCampaign, 'id' | 'status'>) =>
  status === 'approved' ? `${addresses.delivery}&campaign=${id}` : `/?campaign=${id}`

/** A chat that has no campaign yet. */
export const chatAddress = (id: string) => `/?chat=${id}`
export const chatFrom = (address: string) => new URL(address).searchParams.get('chat')?.match(/^[0-9a-f]{32}$/)?.[0] ?? null
