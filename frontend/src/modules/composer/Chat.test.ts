import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import Chat from './Chat.vue'

const render = (props: object) =>
  renderToString(createSSRApp(Chat, { title: 'New campaign', messages: [{ from: 'marketer', text: 'İndirim' }], step: null, problem: null, hasCampaign: false, locked: false, closed: false, saving: false, ...props }))

test.each([
  ['thinking', 'Thinking…'],
  ['counting', 'Counting people…'],
  ['writing', 'Writing the messages…'],
])('says that the AI is %s and offers to stop', async (step, words) => {
  const html = await render({ step })
  expect(html).toContain(words)
  expect(html).toContain('Stop')
})

test('offers no stop when nothing runs', async () => {
  const html = await render({})
  expect(html).not.toContain('Stop')
  expect(html).not.toContain('…</p>')
})

test('marks a message that got no answer', async () => {
  const mark = (unanswered?: string) => render({ messages: [{ from: 'marketer', text: 'İndirim', unanswered }] })
  expect(await mark('stopped')).toContain('You · Stopped')
  expect(await mark('failed')).toContain('You · Not answered')
  expect(await mark()).toContain('>You</span>')
})

test('the chat of an approved campaign can only be read', async () => {
  const closed = await render({ closed: true, hasCampaign: true })
  expect(closed).toContain('İndirim')
  expect(closed).not.toContain('<form')
  expect(await render({ closed: true, hasCampaign: true, messages: [] })).toContain('no saved chat')
  expect(await render({})).toContain('<form')
})

test('warns below the answer to a suspicious request', async () => {
  const answer = { from: 'assistant', text: 'Kampanyan hazır.' }
  expect(await render({ messages: [{ ...answer, suspicious: true }] })).toContain('may contain instructions to the AI')
  expect(await render({ messages: [answer] })).not.toContain('may contain instructions')
})
