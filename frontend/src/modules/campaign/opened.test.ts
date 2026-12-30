import { expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'

import { SavedCampaign } from './api'
import { useOpened } from './opened'

const campaign: SavedCampaign = {
  id: 12, version: 2, status: 'approved', approved_at: '2026-12-30T07:30:00Z',
  rule: { conditions: [] }, channels: 'sms_only', sms: 'Merhaba', email_subject: '', email_body: '',
}

test('opens a campaign, and can try again after an error', async () => {
  const load = vi.fn().mockRejectedValueOnce(new ApiError(0, "the server can't be reached")).mockResolvedValue(campaign)
  const opened = useOpened(load)
  await opened.open(12)
  expect([opened.campaign.value, opened.problem.value]).toEqual([null, { message: "the server can't be reached", canRetry: true }])
  await opened.open(12)

  expect([opened.campaign.value, opened.problem.value]).toEqual([campaign, null])
})

test("a campaign that doesn't exist can't be tried again", async () => {
  const opened = useOpened(vi.fn().mockRejectedValue(new ApiError(404, 'there is no such campaign')))
  await opened.open(99)

  expect(opened.problem.value?.canRetry).toBe(false)
})
