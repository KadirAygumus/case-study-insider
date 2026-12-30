import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import CampaignTable, { type CampaignRow } from './CampaignTable.vue'

const draft: CampaignRow = {
  title: 'Campaign 12', href: '/draft/12', text: 'Merhaba, sepetin bekliyor', channels: 'Only SMS', status: 'draft', created_at: '2026-12-30T12:00:00Z',
}

test('every row has a link, its channels, its state and its date', async () => {
  const rows: CampaignRow[] = [{ ...draft, title: 'Campaign 13', href: '/approved/13', status: 'approved' }, draft]
  const html = await renderToString(createSSRApp(CampaignTable, { rows }))
  const [approved, saved] = html.match(/<tr.*?<\/tr>/gs)?.slice(1) ?? []

  for (const part of ['href="/approved/13"', 'Campaign 13', 'Approved']) expect(approved).toContain(part)
  for (const part of ['href="/draft/12"', 'Campaign 12', 'Only SMS', 'Draft', '30 Dec 2026', 'Merhaba, sepetin bekliyor']) expect(saved).toContain(part)
})
