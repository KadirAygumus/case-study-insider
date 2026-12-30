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

test('an error is not an empty list, and can be tried again', async () => {
  const read = vi.fn().mockRejectedValueOnce(new ApiError(0, 'x')).mockResolvedValueOnce([draft])
  const { campaigns, failed, load } = useCampaigns(read)
  expect([campaigns.value, failed.value]).toEqual([null, false])
  await load()
  expect([campaigns.value, failed.value]).toEqual([null, true])
  await load()

  expect([campaigns.value, failed.value]).toEqual([[draft], false])
})

test('keeps the campaigns when loading them again fails', async () => {
  const read = vi.fn().mockResolvedValueOnce([draft]).mockRejectedValueOnce(new ApiError(0, 'x'))
  const { campaigns, failed, load } = useCampaigns(read)
  await load()
  await load()

  expect([campaigns.value, failed.value]).toEqual([[draft], true])
})
