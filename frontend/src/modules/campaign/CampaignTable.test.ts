import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import type { ListedCampaign } from './api'
import CampaignTable from './CampaignTable.vue'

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
const show = (campaigns: ListedCampaign[]) => renderToString(createSSRApp(CampaignTable, { campaigns }))

test('every campaign has a row with a link, its channels, its state and its date', async () => {
  const html = await show([
    { ...draft, id: 13, status: 'approved', channels: 'email_only', sms: '', email_subject: 'Sepetinde indirim var' },
    draft,
  ])
  const [approved, saved] = html.match(/<tr.*?<\/tr>/gs)?.slice(1) ?? []

  for (const part of ['href="?campaign=13"', 'Campaign 13', 'Only email', 'Approved', 'Sepetinde indirim var']) expect(approved).toContain(part)
  for (const part of ['href="?campaign=12"', 'Campaign 12', 'Only SMS', 'Draft', '30 Dec 2026', 'Merhaba, sepetin bekliyor']) expect(saved).toContain(part)
})
