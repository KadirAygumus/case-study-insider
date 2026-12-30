import { expect, test } from 'vitest'

import type { Condition } from '@/api/types'

import { describeCondition } from './describe'

const condition = (c: Partial<Condition>): Condition => ({ field: 'city', op: 'in', values: [], days: 0, ...c })

test.each<[Partial<Condition>, string]>([
  [{ values: ['İstanbul'] }, 'City is İstanbul'],
  [{ values: ['İstanbul', 'Ankara', 'İzmir'] }, 'City is İstanbul, Ankara or İzmir'],
  [{ field: 'cart_add', op: 'within_days', days: 30 }, 'Added to cart in the last 30 days'],
  [{ field: 'cart_add', op: 'not_within_days', days: 7 }, 'Nothing added to cart in the last 7 days'],
  [{ field: 'purchase', op: 'within_days', days: 1 }, 'Purchased in the last day'],
  [{ field: 'purchase', op: 'not_within_days', days: 30 }, 'No purchase in the last 30 days'],
])('%o reads as "%s"', (c, text) => {
  expect(describeCondition(condition(c))).toBe(text)
})
