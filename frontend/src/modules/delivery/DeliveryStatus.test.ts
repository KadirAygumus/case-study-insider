import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import { Progress, type ChannelProgress } from './api'
import DeliveryStatus from './DeliveryStatus.vue'

const sms: ChannelProgress = {
  channel: 'sms',
  paused: false,
  stopped: false,
  messages: { queued: 20, sending: 5, sent: 70, failed: 4, skipped: 1 },
  may_have_arrived: 2,
  problems: [
    { status: 'failed', reason: 'status 400: nobody can be reached at this address', messages: 3 },
    { status: 'skipped', reason: 'consent was withdrawn', messages: 1 },
  ],
}
const unused: ChannelProgress = { ...sms, channel: 'email', messages: { queued: 0, sending: 0, sent: 0, failed: 0, skipped: 0 }, may_have_arrived: 0, problems: [] }
const done = { messages: { queued: 0, sending: 0, sent: 95, failed: 4, skipped: 1 } }

async function render(changes: Partial<ChannelProgress> = {}, { finished = false, lost = false } = {}) {
  const progress = Progress.parse({ finished, channels: [{ ...sms, ...changes }, unused] })
  const html = await renderToString(createSSRApp(DeliveryStatus, { progress, lost }))
  /** The visible text, without the tags. */
  const text = html.replace(/<[^>]*>/g, ' ').replaceAll('&#39;', "'").replace(/\s+/g, ' ')
  return { html, text }
}

test('shows the progress and the numbers, and no card for a channel without messages', async () => {
  const { html, text } = await render()
  expect(text).toContain('75 of 100 messages (75%)')
  for (const number of ['20 Waiting', '5 Sending', '70 Sent', '4 Failed', '1 Skipped']) expect(text).toContain(number)
  expect(html.match(/<article/g)).toHaveLength(1)
})

test('gives every reason in words, and says when some are missing', async () => {
  const { html, text } = await render()
  const rows = html.match(/<tr.*?<\/tr>/gs)?.slice(1).map((row) => row.replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ').trim())
  expect(rows).toEqual(['nobody can be reached at this address SMS Failed 3', 'consent was withdrawn SMS Skipped 1', 'Other reasons SMS 1'])
  expect(text).not.toContain('status 400')
})

test('has no table when nothing went wrong', async () => {
  const { html } = await render({ messages: { ...sms.messages, failed: 0, skipped: 0 }, problems: [], may_have_arrived: 0 })
  expect(html).not.toContain('<table')
})

test('says when a message without success may still have arrived', async () => {
  expect((await render()).text).toContain('may have arrived')
  expect((await render({ may_have_arrived: 0 })).text).not.toContain('may have arrived')
})

test('says what each channel does, and why nothing moves', async () => {
  expect((await render()).text).toContain('SMS 100 messages Sending')
  expect((await render({ stopped: true })).text).toContain("can't be reached")
  expect((await render({ paused: true })).text).toContain('Paused')
  const finished = (await render({ ...done, stopped: true, paused: true }, { finished: true })).text
  expect(finished).toContain('SMS 100 messages Finished')
  expect(finished).not.toMatch(/can't be reached|Paused/)
})

test('keeps the numbers when the connection is lost', async () => {
  const { html, text } = await render({}, { lost: true })
  expect(text).toContain('75 of 100 messages')
  expect(html).toContain('role="alert"')
})
