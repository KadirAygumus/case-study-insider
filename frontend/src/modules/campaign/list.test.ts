import { expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'

import { ListedCampaign } from './api'
import { useCampaigns } from './list'

const draft = {
  id: 12,
  version: 1,
  status: 'draft',
  rule: { conditions: [] },
  channels: 'sms_only',
  sms: 'Merhaba',
  email_subject: '',
  email_body: '',
  created_at: '2026-12-30T04:15:00.123456Z',
} as const

test('reads the dates that Go sends', () => {
  expect(ListedCampaign.safeParse(draft).success).toBe(true)
  expect(ListedCampaign.safeParse({ ...draft, created_at: '2026-12-30T07:15:00+03:00' }).success).toBe(true)
  expect(ListedCampaign.safeParse({ ...draft, created_at: 'yesterday' }).success).toBe(false)
})

test('an error can be tried again and leaves the start page usable', async () => {
  const read = vi.fn().mockRejectedValueOnce(new ApiError(0, 'x')).mockResolvedValueOnce([draft])
  const { campaigns, failed, load } = useCampaigns(read)
  expect([campaigns.value, failed.value]).toEqual([[], false])
  await load()
  expect([campaigns.value, failed.value]).toEqual([[], true])
  await load()

  expect([campaigns.value, failed.value]).toEqual([[draft], false])
})
