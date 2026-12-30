import { expect, test } from 'vitest'

import { addresses, pageFrom } from './address'

test('every page is found by its own address', () => {
  for (const [page, address] of Object.entries(addresses)) {
    expect(pageFrom(new URL(address, 'http://localhost:3000/?campaign=3').href)).toBe(page)
  }
})

test('a campaign and an unknown page open the composer', () => {
  for (const address of ['/?campaign=12', '/?page=', '/?page=toString', '/?page=x']) {
    expect(pageFrom('http://localhost:3000' + address)).toBe('composer')
  }
})
