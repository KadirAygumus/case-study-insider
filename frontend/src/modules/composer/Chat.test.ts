import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import Chat from './Chat.vue'

const render = (props: object) =>
  renderToString(createSSRApp(Chat, { title: 'New campaign', messages: [{ from: 'marketer', text: 'İndirim' }], step: null, problem: null, hasCampaign: false, locked: false, saving: false, ...props }))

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
