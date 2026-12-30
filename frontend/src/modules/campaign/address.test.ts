import { expect, test } from 'vitest'

import { idFrom } from './address'

test('finds the campaign in the address', () => {
  expect(idFrom('http://localhost:3000/?campaign=12')).toBe(12)
  for (const query of ['', '?campaign=', '?campaign=abc', '?campaign=0', '?campaign=-1', '?campaign=1.5', '?campaign=1e3', '?campaign=99999999999999999999']) {
    expect(idFrom('http://localhost:3000/' + query)).toBeNull()
  }
})
