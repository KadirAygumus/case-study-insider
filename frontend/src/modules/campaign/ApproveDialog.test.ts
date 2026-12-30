import { expect, test } from 'vitest'
import { createSSRApp, h } from 'vue'
import { renderToString } from 'vue/server-renderer'

import type { Campaign, Reach } from '@/api/types'

import ApproveDialog from './ApproveDialog.vue'

const campaign: Campaign = {
  rule: { conditions: [] },
  channels: 'both',
  sms: 'SMS metni',
  email_subject: 'Konu',
  email_body: 'E-posta metni',
}
const reach: Reach = { matched: 187, sms: 128, email: 144, both: 103 }
const render = (changes: Partial<Campaign>, counted: Reach | null) =>
  renderToString(createSSRApp(ApproveDialog, { campaign: { ...campaign, ...changes }, reach: counted, countFailed: false, problem: null, busy: false }))
// Not the style name disabled:opacity-50.
const disabled = / disabled[ >=]/
const sendButton = (html: string) => html.match(/<button(?:(?!<button).)*Send to.*?<\/button>/s)?.[0] ?? ''

test('names the number of people on the button and shows the final texts', async () => {
  const html = await render({}, reach)
  expect(sendButton(html)).toContain('Send to 169 people')
  expect(sendButton(html)).not.toMatch(disabled)
  for (const text of ['SMS metni', 'Konu', 'E-posta metni', '18 people']) expect(html).toContain(text)
})

test("shows no text of a channel that isn't used", async () => {
  const html = await render({ channels: 'sms_only', email_subject: '', email_body: '' }, reach)
  expect(html).toContain('SMS metni')
  expect(html).not.toContain('Email text')
})

test("can't send before the people are counted, or to nobody", async () => {
  expect(sendButton(await render({}, null))).toMatch(disabled)
  expect(sendButton(await render({}, { matched: 5, sms: 0, email: 0, both: 0 }))).toMatch(disabled)
})

/** The visible text, without the tags. */
const words = (html: string) => html.replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ')

test('says how long each text is and how many people get it', async () => {
  const text = words(await render({ channels: 'sms_first' }, reach))
  expect(text).toMatch(/SMS text 9 \/ 160 characters · 128 people/)
  expect(text).toMatch(/Email text Subject 4 \/ 80 · 41 people/)
  expect(text).toContain('SMS first, email if not allowed')
  // Nobody has been counted yet, which isn't the same as nobody.
  expect(words(await render({}, null))).not.toMatch(/\d+ people/)
})

test('shows the audience that the page gives it, and warns that sending is final', async () => {
  const props = { campaign, reach, countFailed: false, problem: null, busy: false }
  const html = await renderToString(createSSRApp({ render: () => h(ApproveDialog, props, { audience: () => 'City is İstanbul' }) }))
  expect(html).toContain('City is İstanbul')
  expect(html).toMatch(/bg-warning-container(?:(?!<\/dialog).)*Sending can(?:'|&#39;)t be undone/s)
})
