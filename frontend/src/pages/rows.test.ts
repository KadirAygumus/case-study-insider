import { expect, test } from 'vitest'

import type { ListedCampaign } from '@/modules/campaign/api'

import { rowsOf } from './rows'

const campaign: ListedCampaign = {
  id: 12, version: 1, status: 'draft', approved_at: null, created_at: '2026-12-30T08:00:00Z',
  rule: { conditions: [] }, channels: 'sms_only', sms: 'Merhaba', email_subject: '', email_body: '',
}
const chat = { id: 'abc', request: 'İndirim gönder', created_at: '2026-12-30T09:00:00Z' }

test('shows campaigns and unfinished requests together, the newest first', () => {
  const email: ListedCampaign = { ...campaign, id: 13, status: 'approved', channels: 'email_only', sms: '', email_subject: 'Konu', created_at: '2026-12-30T10:00:00Z' }
  expect(rowsOf([email, campaign], [chat])).toEqual([
    { title: 'Campaign 13', composer: '/?campaign=13', delivery: '/?page=delivery&campaign=13', text: 'Konu', channels: 'Only email', status: 'approved', created_at: email.created_at },
    { title: 'New request', composer: '/?chat=abc', delivery: null, text: 'İndirim gönder', channels: 'Not chosen yet', status: 'draft', created_at: chat.created_at },
    { title: 'Campaign 12', composer: '/?campaign=12', delivery: null, text: 'Merhaba', channels: 'Only SMS', status: 'draft', created_at: campaign.created_at },
  ])
})

test('has at most 20 rows', () => {
  expect(rowsOf(Array(15).fill(campaign), Array(15).fill(chat))).toHaveLength(20)
})
