import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import CampaignTable, { type CampaignRow } from './CampaignTable.vue'

const draft: CampaignRow = {
  title: 'Campaign 12', composer: '/composer/12', delivery: null, text: 'Merhaba, sepetin bekliyor', channels: 'Only SMS', status: 'draft', created_at: '2026-12-30T12:00:00Z',
}

test('every row has its buttons, its channels, its state and its date', async () => {
  const rows: CampaignRow[] = [{ ...draft, title: 'Campaign 13', composer: '/composer/13', delivery: '/delivery/13', status: 'approved' }, draft]
  const html = await renderToString(createSSRApp(CampaignTable, { rows }))
  const [approved, saved] = html.match(/<tr.*?<\/tr>/gs)?.slice(1) ?? []

  for (const part of ['href="/composer/13"', 'href="/delivery/13"', 'View delivery', 'Campaign 13', 'Approved']) expect(approved).toContain(part)
  for (const part of ['href="/composer/12"', 'Open in composer', 'Campaign 12', 'Only SMS', 'Draft', '30 Dec 2026', 'Merhaba, sepetin bekliyor']) expect(saved).toContain(part)
  expect(saved).not.toContain('View delivery')
})
