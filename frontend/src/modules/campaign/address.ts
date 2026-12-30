// The address names the open campaign, so that it is still there after a reload.

const name = 'campaign'

export function idFrom(address: string): number | null {
  const text = new URL(address).searchParams.get(name) ?? ''
  const id = Number(text)
  return /^[1-9]\d*$/.test(text) && Number.isSafeInteger(id) ? id : null
}
