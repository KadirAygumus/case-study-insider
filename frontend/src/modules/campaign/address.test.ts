import { expect, test } from 'vitest'

import { addressWith, idFrom, linkTo } from './address'

test('finds the campaign in the address', () => {
  expect(idFrom('http://localhost:3000/?campaign=12')).toBe(12)
  for (const query of ['', '?campaign=', '?campaign=abc', '?campaign=0', '?campaign=-1', '?campaign=1.5', '?campaign=1e3', '?campaign=99999999999999999999']) {
    expect(idFrom('http://localhost:3000/' + query)).toBeNull()
  }
})

test('puts the campaign into the address and removes it again', () => {
  expect(addressWith('http://localhost:3000/', 12)).toBe('http://localhost:3000/?campaign=12')
  expect(addressWith('http://localhost:3000/?campaign=12', null)).toBe('http://localhost:3000/')
})

test('a link to a campaign opens that campaign', () => {
  expect(idFrom(new URL(linkTo(12), 'http://localhost:3000/?campaign=3').href)).toBe(12)
})
