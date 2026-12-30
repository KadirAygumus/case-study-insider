import { expect, test, vi } from 'vitest'

import type { Reach, Rule } from '@/api/types'

import { useReach } from './reach'

const rule: Rule = { conditions: [] }
const reach = (matched: number): Reach => ({ matched, sms: 0, email: 0, both: 0 })

test('counts the people of a saved rule', async () => {
  const audience = useReach(async () => reach(187))
  audience.show(reach(5))
  const counting = audience.count(rule)
  expect(audience.reach.value).toBeNull()
  await counting

  expect([audience.reach.value, audience.failed.value]).toEqual([reach(187), false])
})

test('says when counting failed, and can count again', async () => {
  const count = vi.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValue(reach(5))
  const audience = useReach(count)
  await audience.count(rule)
  expect([audience.reach.value, audience.failed.value]).toEqual([null, true])
  await audience.count(rule)

  expect([audience.reach.value, audience.failed.value]).toEqual([reach(5), false])
})

test('a slow count never replaces newer numbers', async () => {
  let finish = (_: Reach) => {}
  const audience = useReach(() => new Promise((resolve) => (finish = resolve)))
  const slow = audience.count(rule)
  audience.show(reach(7))
  finish(reach(187))
  await slow

  expect(audience.reach.value).toEqual(reach(7))
})
