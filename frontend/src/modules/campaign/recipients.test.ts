import { expect, test } from 'vitest'

import type { Channels } from '@/api/types'

import { countRecipients } from './recipients'

// 128 + 144 - 103 = 169 people agreed to at least one channel.
const reach = { matched: 187, sms: 128, email: 144, both: 103 }

test.each<[Channels, ReturnType<typeof countRecipients>]>([
  ['both', { sms: 128, email: 144, people: 169, skipped: 18 }],
  ['sms_only', { sms: 128, email: 0, people: 128, skipped: 59 }],
  ['email_only', { sms: 0, email: 144, people: 144, skipped: 43 }],
  ['sms_first', { sms: 128, email: 41, people: 169, skipped: 18 }],
  ['email_first', { sms: 25, email: 144, people: 169, skipped: 18 }],
])('counts who gets what with %s', (channels, expected) => {
  expect(countRecipients(channels, reach)).toEqual(expected)
})
