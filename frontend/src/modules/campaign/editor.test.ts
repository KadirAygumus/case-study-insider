import { expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'
import type { Campaign } from '@/api/types'

import type { CampaignApi, SavedCampaign } from './api'
import { useEditor } from './editor'

const campaign: Campaign = {
  rule: { conditions: [{ field: 'city', op: 'in', values: ['İstanbul'], days: 0 }] },
  channels: 'both',
  sms: 'Merhaba',
  email_subject: 'Konu',
  email_body: 'Metin',
}
const saved = (version: number, changes: Partial<SavedCampaign> = {}): SavedCampaign => ({ ...campaign, id: 7, version, status: 'draft', ...changes })

function start(changes: Partial<CampaignApi> = {}) {
  const api = {
    create: vi.fn<CampaignApi['create']>(async (c) => saved(1, c)),
    update: vi.fn<CampaignApi['update']>(async (_, version, c) => saved(version + 1, c)),
    load: vi.fn<CampaignApi['load']>(async () => saved(4)),
    ...changes,
  }
  return { api, editor: useEditor(api) }
}

test('the first save creates a campaign and the next one updates it', async () => {
  const { api, editor } = start()
  editor.show(campaign)
  expect([editor.id.value, editor.unsaved.value]).toEqual([null, true])
  await editor.save()
  expect([editor.id.value, editor.unsaved.value]).toEqual([7, false])

  editor.edit({ sms: 'Selam' })
  expect(editor.unsaved.value).toBe(true)
  await editor.save()
  editor.edit({ sms: 'Selam!' })
  await editor.save()

  expect(api.create).toHaveBeenCalledExactlyOnceWith(campaign)
  expect(vi.mocked(api.update).mock.calls).toEqual([
    [7, 1, { ...campaign, sms: 'Selam' }],
    [7, 2, { ...campaign, sms: 'Selam!' }],
  ])
})

test("a channel that isn't used sends no text, but the page remembers it", async () => {
  const { api, editor } = start()
  editor.show(campaign)
  editor.edit({ channels: 'sms_only' })
  expect(editor.current.value).toEqual({ ...campaign, channels: 'sms_only', email_subject: '', email_body: '' })
  await editor.save()
  expect(api.create).toHaveBeenCalledWith(editor.current.value)
  editor.edit({ channels: 'email_only' })
  expect(editor.current.value).toEqual({ ...campaign, channels: 'email_only', sms: '' })
  editor.edit({ channels: 'both' })

  expect(editor.current.value).toEqual(campaign)
})

test('saves only complete texts within the limits', async () => {
  const { api, editor } = start()
  editor.show({ ...campaign, sms: 'x'.repeat(160), email_subject: 'x'.repeat(80) })
  expect(editor.mistakes.value).toEqual({})
  editor.edit({ sms: 'x'.repeat(161), email_subject: 'x'.repeat(81), email_body: ' ' })
  expect(editor.mistakes.value).toEqual({
    sms: 'The SMS is longer than 160 characters.',
    email_subject: 'The email subject is longer than 80 characters.',
    email_body: 'The email has no text.',
  })
  await editor.save()
  expect(api.create).not.toHaveBeenCalled()

  editor.edit({ channels: 'sms_only', sms: 'Merhaba' })
  expect(editor.mistakes.value).toEqual({})
})

test('text written while saving stays unsaved', async () => {
  let finish = () => {}
  const { editor } = start({ create: (c) => new Promise((resolve) => (finish = () => resolve(saved(1, c)))) })
  editor.show(campaign)
  const saving = editor.save()
  expect(editor.busy.value).toBe(true)
  editor.edit({ sms: 'Selam' })
  finish()
  await saving

  expect([editor.busy.value, editor.unsaved.value, editor.campaign.value?.sms]).toEqual([false, true, 'Selam'])
})

test('a second click while saving does nothing', async () => {
  const { api, editor } = start()
  editor.show(campaign)
  await Promise.all([editor.save(), editor.save()])

  expect(api.create).toHaveBeenCalledOnce()
})

test('a version from another tab is not overwritten', async () => {
  const { editor } = start({ update: vi.fn().mockRejectedValue(new ApiError(409, 'the campaign was changed in the meantime')) })
  await editor.load(7)
  editor.edit({ sms: 'Selam' })
  await editor.save()

  expect(editor.problem.value).toEqual({ message: 'the campaign was changed in the meantime', outdated: true })
  expect([editor.campaign.value?.sms, editor.unsaved.value]).toEqual(['Selam', true])
  await editor.load(7)
  expect([editor.problem.value, editor.campaign.value?.sms, editor.unsaved.value]).toEqual([null, 'Merhaba', false])
})

test('after another error the text stays and saving works again', async () => {
  const create = vi.fn<CampaignApi['create']>().mockRejectedValueOnce(new ApiError(0, "the server can't be reached")).mockResolvedValue(saved(1))
  const { editor } = start({ create })
  editor.show(campaign)
  await editor.save()
  expect(editor.problem.value).toEqual({ message: "the server can't be reached", outdated: false })
  expect(editor.busy.value).toBe(false)
  await editor.save()

  expect([editor.problem.value, editor.unsaved.value]).toEqual([null, false])
})

test('opens a saved campaign and continues with its version', async () => {
  const { api, editor } = start()
  await editor.load(7)
  expect([editor.id.value, editor.campaign.value, editor.unsaved.value]).toEqual([7, campaign, false])
  editor.show({ ...campaign, sms: 'from the AI' })
  await editor.save()

  expect(api.update).toHaveBeenCalledWith(7, 4, { ...campaign, sms: 'from the AI' })
})

test("a new campaign doesn't show that an old one couldn't be opened", async () => {
  const { editor } = start({ load: vi.fn().mockRejectedValue(new ApiError(404, 'campaign not found')) })
  await editor.load(999)
  expect(editor.problem.value?.message).toBe('campaign not found')
  editor.show(campaign)

  expect(editor.problem.value).toBeNull()
})

test("an approved campaign can't be edited or saved", async () => {
  const { api, editor } = start({ load: async () => saved(4, { status: 'approved' }) })
  await editor.load(7)
  editor.edit({ sms: 'Selam' })
  await editor.save()

  expect([editor.approved.value, editor.campaign.value?.sms]).toEqual([true, 'Merhaba'])
  expect(api.update).not.toHaveBeenCalled()
})

test('after starting over, saving creates another campaign', async () => {
  const { api, editor } = start()
  await editor.load(7)
  editor.startOver()
  expect([editor.id.value, editor.campaign.value]).toEqual([null, null])
  editor.show(campaign)
  await editor.save()

  expect(api.create).toHaveBeenCalledOnce()
  expect(api.update).not.toHaveBeenCalled()
})

test('starting over ignores a save that is still running', async () => {
  const finish: (() => void)[] = []
  const { api, editor } = start({ create: vi.fn<CampaignApi['create']>((c) => new Promise((resolve) => finish.push(() => resolve(saved(1, c))))) })
  editor.show(campaign)
  const old = editor.save()
  editor.startOver()
  editor.show({ ...campaign, sms: 'new' })
  void editor.save()
  finish[0]?.()
  await old

  // The new campaign is still being saved, and doesn't get the number of the old one.
  expect(api.create).toHaveBeenCalledTimes(2)
  expect([editor.id.value, editor.busy.value]).toEqual([null, true])
})
