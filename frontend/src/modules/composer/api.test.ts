import { afterEach, expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'

import { compose, ComposeAnswer, type Update } from './api'

const proposal = {
  rule: { conditions: [{ field: 'city', op: 'in', values: ['İstanbul'], days: 0 }] },
  channels: 'sms_first',
  sms: 'Merhaba',
  email_subject: 'Konu',
  email_body: 'Metin',
  notes: [],
  reply: 'Kampanyan hazır.',
  reach: { matched: 187, sms: 128, email: 144, both: 103 },
}
const fits = (answer: unknown) => ComposeAnswer.safeParse(answer).success

test('accepts a question or a proposal, but not an empty answer', () => {
  expect(fits({ llm: 'mock', question: 'Hangi kanal?', proposal: null, counts: [], suspicious: false })).toBe(true)
  expect(fits({ llm: 'mock', question: '', proposal, counts: [], suspicious: false })).toBe(true)
  expect(fits({ llm: 'mock', question: '', proposal: null, counts: [], suspicious: false })).toBe(false)
})

test("refuses a campaign the page can't show", () => {
  expect(fits({ llm: 'mock', question: '', proposal: { ...proposal, channels: 'fax' }, suspicious: false })).toBe(false)
  expect(fits({ llm: 'mock', question: '', proposal: { ...proposal, reach: { matched: 187 } }, suspicious: false })).toBe(false)
})

const texts = { sms: 'Mer', email_subject: '', email_body: '' }
const result = { llm: 'mock', question: '', proposal, suspicious: false }

afterEach(() => void vi.unstubAllGlobals())

async function composeFrom(...lines: unknown[]) {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(lines.map((line) => JSON.stringify(line) + '\n').join(''))))
  const updates: Update[] = []
  const request = { request: 'x', answers: [], campaign: null }
  const answer = await compose(request, (update) => updates.push(update), new AbortController().signal)
  return { answer, updates }
}

test('shows every step and returns the last line', async () => {
  expect(await composeFrom({ type: 'thinking' }, { type: 'counting' }, { type: 'writing', texts }, { type: 'result', result })).toEqual({
    answer: result,
    updates: [{ type: 'thinking' }, { type: 'counting' }, { type: 'writing', texts }],
  })
})

test('an error can also come after the first line', async () => {
  const error = "the assistant can't be reached"
  await expect(composeFrom({ type: 'thinking' }, { type: 'error', error })).rejects.toEqual(new ApiError(502, error))
})

test('texts without the checked campaign at the end are no answer', async () => {
  await expect(composeFrom({ type: 'writing', texts })).rejects.toEqual(new ApiError(0, "the server can't be reached"))
})
