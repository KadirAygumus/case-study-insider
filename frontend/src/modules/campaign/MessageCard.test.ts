import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import type { Campaign } from '@/api/types'

import MessageCard from './MessageCard.vue'

const campaign: Campaign = {
  rule: { conditions: [] },
  channels: 'both',
  sms: 'Merhaba {{first_name}}!',
  email_subject: 'Konu',
  email_body: 'Metin',
}
const render = (changes: Partial<Campaign>) => renderToString(createSSRApp(MessageCard, { campaign: { ...campaign, ...changes }, mistakes: {}, locked: false }))

test('shows a tab only for the channels the campaign uses', async () => {
  const both = await render({ channels: 'email_first' })
  expect(both.match(/role="tab"/g)).toHaveLength(2)

  const email = await render({ channels: 'email_only', sms: '' })
  expect(email.match(/role="tab"/g)).toHaveLength(1)
  expect(email).toContain('Metin')
})

test('never runs HTML from the texts', async () => {
  expect(await render({ sms: '<img src=x onerror=alert(1)>' })).not.toContain('<img')
})
