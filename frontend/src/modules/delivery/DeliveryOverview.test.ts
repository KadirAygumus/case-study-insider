import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import { Overview } from './api'
import DeliveryOverview from './DeliveryOverview.vue'

const none = { queued: 0, sending: 0, sent: 0, failed: 0, skipped: 0 }
const overview = Overview.parse({
  finished: true,
  channels: [
    { channel: 'sms', paused: false, stopped: false, messages: { ...none, sent: 1330 } },
    { channel: 'email', paused: false, stopped: false, messages: none },
  ],
})

async function render(props: object) {
  const html = await renderToString(createSSRApp(DeliveryOverview, { overview, lost: false, ...props }))
  return html.replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ')
}

test('shows both channels, also one without messages', async () => {
  const text = await render({})
  for (const part of ['SMS 1,330 messages Finished', '1,330 Sent', 'Email 0 messages No messages yet.']) expect(text).toContain(part)
})

test('says when the totals may be old, and keeps them', async () => {
  const text = await render({ lost: true })
  expect(text).toContain('These numbers may be old.')
  expect(text).toContain('1,330 Sent')
  expect(await render({ lost: true, overview: null })).not.toContain('may be old')
})
