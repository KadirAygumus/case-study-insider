import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import type { ListedCampaign } from './api'
import CampaignPicker from './CampaignPicker.vue'

const campaign: ListedCampaign = {
  id: 12, version: 1, status: 'approved', approved_at: '2026-12-30T12:00:00Z', created_at: '2026-12-29T12:00:00Z',
  rule: { conditions: [] }, channels: 'email_only', sms: '', email_subject: 'Konu', email_body: 'Merhaba',
}

test('marks the chosen campaign and shows when each one was approved', async () => {
  const html = await renderToString(createSSRApp(CampaignPicker, { campaigns: [{ ...campaign, id: 13 }, campaign], selected: 12 }))
  const [other, chosen] = html.match(/<button.*?<\/button>/gs) ?? []

  expect(other).toContain('aria-pressed="false"')
  for (const part of ['aria-pressed="true"', 'Campaign 12', 'Only email', '30 Dec 2026', 'Konu']) expect(chosen).toContain(part)
})
