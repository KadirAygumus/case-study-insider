import { expect, test } from 'vitest'

import type { ChannelProgress } from './api'
import { addUp, countResults, usedChannels } from './counts'

const none = { queued: 0, sending: 0, sent: 0, failed: 0, skipped: 0 }
const channel = (name: 'sms' | 'email', messages: Partial<typeof none>): ChannelProgress => ({
  channel: name, paused: false, stopped: false, messages: { ...none, ...messages }, may_have_arrived: 0, problems: [],
})

test('a message has a result once it is sent, failed or skipped', () => {
  expect(countResults({ queued: 20, sending: 5, sent: 70, failed: 4, skipped: 1 })).toEqual({ done: 75, total: 100, percent: 75 })
})

test('says 100 percent only when everything is done', () => {
  expect(countResults({ ...none, queued: 1, sent: 999 }).percent).toBe(99)
  expect(countResults({ ...none, sent: 3 }).percent).toBe(100)
  expect(countResults(none).percent).toBe(0)
})

test('adds the channels up and leaves out one without messages', () => {
  const channels = [channel('sms', { sent: 2, failed: 1 }), channel('email', { sent: 3, queued: 4 })]
  expect(addUp(channels)).toEqual({ ...none, sent: 5, failed: 1, queued: 4 })
  expect(usedChannels([channel('sms', { queued: 1 }), channel('email', {})]).map((c) => c.channel)).toEqual(['sms'])
})
