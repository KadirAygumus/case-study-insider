import { expect, test } from 'vitest'

import { ListedCampaign } from './api'

const draft = {
  id: 12, version: 1, status: 'draft', approved_at: null, created_at: '2026-12-30T04:15:00.123456Z',
  rule: { conditions: [] }, channels: 'sms_only', sms: 'Merhaba', email_subject: '', email_body: '',
}

test('reads the dates that Go sends', () => {
  expect(ListedCampaign.safeParse(draft).success).toBe(true)
  expect(ListedCampaign.safeParse({ ...draft, created_at: '2026-12-30T07:15:00+03:00' }).success).toBe(true)
  expect(ListedCampaign.safeParse({ ...draft, created_at: 'yesterday' }).success).toBe(false)
})
