import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import type { ListedCampaign } from './api'
import CampaignList from './CampaignList.vue'

const draft: ListedCampaign = {
  id: 12,
  version: 1,
  status: 'draft',
  rule: { conditions: [] },
  channels: 'sms_only',
  sms: 'Merhaba, sepetin bekliyor',
  email_subject: '',
  email_body: '',
  created_at: '2026-12-30T04:15:00Z',
}
const show = (campaigns: ListedCampaign[], failed = false) => renderToString(createSSRApp(CampaignList, { campaigns, failed }))

test('every campaign is a link with its state, its date and its text', async () => {
  const html = await show([
    { ...draft, id: 13, status: 'approved', channels: 'email_only', sms: '', email_subject: 'Sepetinde indirim var' },
    draft,
  ])
  const [approved, saved] = html.match(/<a .*?<\/a>/gs) ?? []

  for (const part of ['href="?campaign=13"', 'Campaign 13', 'Approved', 'Sepetinde indirim var']) expect(approved).toContain(part)
  for (const part of ['href="?campaign=12"', 'Campaign 12', 'Draft', '30 Dec 2026', 'Merhaba, sepetin bekliyor']) expect(saved).toContain(part)
})

test('says when the campaigns could not be read', async () => {
  expect(await show([], true)).toContain('Try again')
  expect(await show([draft])).not.toContain('Try again')
})
