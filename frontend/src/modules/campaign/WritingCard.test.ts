import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import WritingCard from './WritingCard.vue'

const render = (texts: object) =>
  renderToString(createSSRApp(WritingCard, { texts: { sms: '', email_subject: '', email_body: '', ...texts } }))

test('shows only the messages that have a text yet', async () => {
  const email = await render({ email_body: 'Merhaba {{first_name}}' })
  expect(email).toContain('Merhaba')
  expect(email).toContain('Email')
  expect(email).not.toContain('SMS')

  const both = await render({ sms: 'Kısa', email_subject: 'Konu' })
  expect(both).toContain('Kısa')
  expect(both).toContain('Konu')
})

test('nothing in it can be edited', async () => {
  expect(await render({ sms: 'Kısa', email_subject: 'Konu', email_body: 'Metin' })).not.toMatch(/<(input|textarea|button|select)/)
})

test('never runs HTML from the texts', async () => {
  expect(await render({ sms: '<img src=x onerror=alert(1)>' })).not.toContain('<img')
})
