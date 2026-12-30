import { expect, test } from 'vitest'

import { addresses, chatAddress, chatFrom, composerAddress, deliveryAddress, pageFrom } from './address'

const here = 'http://localhost:3000/?campaign=3'
const pageAt = (address: string) => pageFrom(new URL(address, here).href)

test('every page in the menu is found by its own address', () => {
  for (const [page, address] of Object.entries(addresses)) expect(pageAt(address)).toBe(page)
})

test('a campaign has an address in the composer and one for its delivery', () => {
  for (const [page, address] of [['composer', composerAddress(12)], ['delivery', deliveryAddress(12)]] as const) {
    expect([pageAt(address), new URL(address, here).searchParams.get('campaign')]).toEqual([page, '12'])
  }
})

test('an unknown page opens the composer', () => {
  for (const address of ['/?page=', '/?page=toString', '/?page=x']) expect(pageAt(address)).toBe('composer')
})

test('a chat without a campaign has its own address', () => {
  const id = '0123456789abcdef'.repeat(2)
  expect([pageAt(chatAddress(id)), chatFrom(new URL(chatAddress(id), here).href)]).toEqual(['composer', id])
  for (const query of ['', '?chat=', '?chat=12', `?chat=${id}/x`]) expect(chatFrom('http://localhost:3000/' + query)).toBeNull()
})
