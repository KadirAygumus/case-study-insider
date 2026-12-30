// Which page an address opens. A few pages don't need a library for this.

/** The pages in the menu. */
export const addresses = { composer: '/', delivery: '/?page=delivery', campaigns: '/?page=campaigns' }
export type Page = keyof typeof addresses

export function pageFrom(address: string): Page {
  const page = new URL(address).searchParams.get('page')
  return page === 'delivery' || page === 'campaigns' ? page : 'composer'
}

/** An approved campaign can only be read there. */
export const composerAddress = (id: number) => `/?campaign=${id}`
/** Only for an approved campaign, because a draft has no delivery yet. */
export const deliveryAddress = (id: number) => `${addresses.delivery}&campaign=${id}`

/** A chat that has no campaign yet. */
export const chatAddress = (id: string) => `/?chat=${id}`
export const chatFrom = (address: string) => new URL(address).searchParams.get('chat')?.match(/^[0-9a-f]{32}$/)?.[0] ?? null
