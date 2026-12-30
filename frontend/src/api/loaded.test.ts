import { expect, test, vi } from 'vitest'

import { useLoaded } from './loaded'

test('an error is not an empty answer, and can be tried again', async () => {
  const { answer, failed, load } = useLoaded(vi.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValueOnce(['a']))
  expect([answer.value, failed.value]).toEqual([null, false])
  await load()
  expect([answer.value, failed.value]).toEqual([null, true])
  await load()

  expect([answer.value, failed.value]).toEqual([['a'], false])
})

test('keeps the answer when loading it again fails', async () => {
  const { answer, failed, load } = useLoaded(vi.fn().mockResolvedValueOnce(['a']).mockRejectedValueOnce(new Error('x')))
  await load()
  await load()

  expect([answer.value, failed.value]).toEqual([['a'], true])
})
