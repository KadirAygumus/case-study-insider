// Which page an address opens. A few pages don't need a library for this.

export const addresses = { composer: '/', campaigns: '/?page=campaigns' }
export type Page = keyof typeof addresses

export function pageFrom(address: string): Page {
  return new URL(address).searchParams.get('page') === 'campaigns' ? 'campaigns' : 'composer'
}
