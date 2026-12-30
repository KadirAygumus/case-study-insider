import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import { Progress, type ChannelProgress } from './api'
import DeliveryCard from './DeliveryCard.vue'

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

/** The visible text, without the tags. */
async function render(changes: Partial<ChannelProgress> = {}, finished = false) {
  const progress = Progress.parse({ finished, channels: [{ ...sms, ...changes }, unused] })
  const html = await renderToString(createSSRApp(DeliveryCard, { progress, lost: false }))
  return { html, text: html.replace(/<[^>]*>/g, ' ').replaceAll('&#39;', "'").replace(/\s+/g, ' ') }
}

test('shows the numbers and leaves out a channel without messages', async () => {
  const { html, text } = await render()
  for (const number of ['70 sent', '25 waiting', '4 failed', '1 skipped']) expect(text).toContain(number)
  // 75 of 100 messages have a result.
  expect(html).toMatch(/aria-valuenow="75"[^>]*aria-valuemax="100"|aria-valuemax="100"[^>]*aria-valuenow="75"/)
  expect(html.match(/role="progressbar"/g)).toHaveLength(1)
})

test('gives every reason in words, and says when some are missing', async () => {
  const { text } = await render()
  expect(text).toContain('3 failed: nobody can be reached at this address')
  expect(text).toContain('1 skipped: consent was withdrawn')
  expect(text).toContain('1 for other reasons')
  expect(text).not.toContain('status 400')
})

test('says when a message without success may still have arrived', async () => {
  expect((await render()).text).toContain('2 of them may have arrived')
  expect((await render({ may_have_arrived: 0 })).text).not.toContain('may have arrived')
})

test('says why nothing moves, but only while messages are waiting', async () => {
  expect((await render({ stopped: true })).text).toContain("can't be reached")
  expect((await render({ paused: true })).text).toContain('paused')
  const done = { messages: { queued: 0, sending: 0, sent: 95, failed: 4, skipped: 1 } }
  expect((await render({ ...done, stopped: true, paused: true }, true)).text).not.toMatch(/can't be reached|paused/)
})

test('keeps the numbers when the connection is lost', async () => {
  const progress = Progress.parse({ finished: false, channels: [sms] })
  const html = await renderToString(createSSRApp(DeliveryCard, { progress, lost: true }))
  expect(html).toContain('role="progressbar"')
  expect(html).toContain('role="alert"')
})
