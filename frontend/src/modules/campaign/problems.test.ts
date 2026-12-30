import { expect, test } from 'vitest'

import { explain } from './problems'

test('only says that nothing was sent when that is certain', () => {
  const approving = (status: number) => explain({ during: 'approve', message: 'x', status })

  expect(approving(422)).toMatch(/^Nothing was sent/)
  expect(approving(409)).toMatch(/^Nothing was sent/)
  // The answer got lost, so the approval may have worked.
  for (const unclear of [0, 200, 500, 502]) expect(approving(unclear)).not.toContain('Nothing was sent')
})

test('only says that nothing was saved when that is certain', () => {
  const saving = (status: number) => explain({ during: 'save', message: 'x', status })

  expect(saving(400)).toContain('not saved')
  for (const unclear of [0, 200, 500, 502]) {
    expect(saving(unclear)).not.toContain('not saved')
    expect(saving(unclear)).toContain('save again')
  }
})
