import { expect, test } from 'vitest'

import { ListedCampaign } from './api'
import { lastApproved } from './list'

const draft: ListedCampaign = {
  id: 12,
  version: 1,
  status: 'draft',
  approved_at: null,
  rule: { conditions: [] },
  channels: 'sms_only',
  sms: 'Merhaba',
  email_subject: '',
  email_body: '',
  created_at: '2026-12-30T04:15:00.123456Z',
}

test('reads the dates that Go sends', () => {
  expect(ListedCampaign.safeParse(draft).success).toBe(true)
  expect(ListedCampaign.safeParse({ ...draft, created_at: '2026-12-30T07:15:00+03:00' }).success).toBe(true)
  expect(ListedCampaign.safeParse({ ...draft, created_at: 'yesterday' }).success).toBe(false)
})

test('finds the campaign that was approved last, which is not always the newest one', () => {
  const approvedAt = (id: number, approved_at: string): ListedCampaign => ({ ...draft, id, status: 'approved', approved_at })
  const older = approvedAt(14, '2026-12-30T08:00:00Z')
  const last = approvedAt(13, '2026-12-30T09:00:00Z')

  expect(lastApproved([{ ...draft, id: 15 }, older, last])).toEqual(last)
  expect(lastApproved([draft])).toBeNull()
})
