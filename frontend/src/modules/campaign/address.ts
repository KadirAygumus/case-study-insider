// The address names the open campaign, so that it is still there after a reload.

const name = 'campaign'

export function idFrom(address: string): number | null {
  const text = new URL(address).searchParams.get(name) ?? ''
  const id = Number(text)
  return /^[1-9]\d*$/.test(text) && Number.isSafeInteger(id) ? id : null
}

export function addressWith(address: string, id: number | null): string {
  const url = new URL(address)
  if (id === null) url.searchParams.delete(name)
  else url.searchParams.set(name, String(id))
  return url.href
}

/** Opens the page again with this campaign. */
export const linkTo = (id: number) => `?${name}=${id}`
