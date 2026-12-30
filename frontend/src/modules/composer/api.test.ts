import { expect, test } from 'vitest'

import { ComposeAnswer } from './api'

const proposal = {
  rule: { conditions: [{ field: 'city', op: 'in', values: ['İstanbul'], days: 0 }] },
  channels: 'sms_first',
  sms: 'Merhaba',
  email_subject: 'Konu',
  email_body: 'Metin',
  notes: [],
  reach: { matched: 187, sms: 128, email: 144, both: 103 },
}
const fits = (answer: unknown) => ComposeAnswer.safeParse(answer).success

test('accepts a question or a proposal, but not an empty answer', () => {
  expect(fits({ llm: 'mock', question: 'Hangi kanal?', proposal: null, counts: [] })).toBe(true)
  expect(fits({ llm: 'mock', question: '', proposal, counts: [] })).toBe(true)
  expect(fits({ llm: 'mock', question: '', proposal: null, counts: [] })).toBe(false)
})

test("refuses a campaign the page can't show", () => {
  expect(fits({ llm: 'mock', question: '', proposal: { ...proposal, channels: 'fax' } })).toBe(false)
  expect(fits({ llm: 'mock', question: '', proposal: { ...proposal, reach: { matched: 187 } } })).toBe(false)
})
