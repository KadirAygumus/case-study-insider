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
const saved = (version: number, changes: Partial<SavedCampaign> = {}): SavedCampaign => ({ ...campaign, id: 7, version, status: 'draft', approved_at: null, ...changes })

function start(changes: Partial<CampaignApi> = {}) {
  const api = {
    create: vi.fn<CampaignApi['create']>(async (c) => saved(1, c)),
    update: vi.fn<CampaignApi['update']>(async (_, version, c) => saved(version + 1, c)),
    load: vi.fn<CampaignApi['load']>(async () => saved(4)),
    approve: vi.fn<CampaignApi['approve']>(async (_, version) => saved(version, { status: 'approved' })),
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

  expect(api.create).toHaveBeenCalledExactlyOnceWith(campaign, expect.any(String))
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
  expect(api.create).toHaveBeenCalledWith(editor.current.value, expect.any(String))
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

  expect(editor.problem.value).toEqual({ during: 'save', message: 'the campaign was changed in the meantime', status: 409 })
  expect([editor.campaign.value?.sms, editor.unsaved.value]).toEqual(['Selam', true])
  await editor.load(7)
  expect([editor.problem.value, editor.campaign.value?.sms, editor.unsaved.value]).toEqual([null, 'Merhaba', false])
})

test('after another error the text stays and saving works again', async () => {
  const create = vi.fn<CampaignApi['create']>().mockRejectedValueOnce(new ApiError(0, "the server can't be reached")).mockResolvedValue(saved(1))
  const { editor } = start({ create })
  editor.show(campaign)
  await editor.save()
  expect(editor.problem.value).toEqual({ during: 'save', message: "the server can't be reached", status: 0 })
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

test('approves the saved version, and then it can no longer change', async () => {
  const { api, editor } = start()
  await editor.load(7)
  await editor.approve()
  editor.edit({ sms: 'Selam' })
  await editor.approve()

  expect(api.approve).toHaveBeenCalledExactlyOnceWith(7, 4)
  expect([editor.approved.value, editor.unsaved.value, editor.campaign.value]).toEqual([true, false, campaign])
})

test('approves only what is saved', async () => {
  const { api, editor } = start()
  await editor.approve()
  editor.show(campaign)
  await editor.approve()
  await editor.save()
  editor.edit({ sms: 'Selam' })
  await editor.approve()

  expect(api.approve).not.toHaveBeenCalled()
})

test('a second click while approving does nothing', async () => {
  const { api, editor } = start()
  await editor.load(7)
  await Promise.all([editor.approve(), editor.approve()])

  expect(api.approve).toHaveBeenCalledOnce()
})

test('after a lost connection the same version can be approved again', async () => {
  const approve = vi.fn<CampaignApi['approve']>().mockRejectedValueOnce(new ApiError(0, "the server can't be reached")).mockResolvedValue(saved(4, { status: 'approved' }))
  const { editor } = start({ approve })
  await editor.load(7)
  await editor.approve()
  expect(editor.problem.value).toEqual({ during: 'approve', message: "the server can't be reached", status: 0 })
  expect(editor.approved.value).toBe(false)
  await editor.approve()

  expect(approve.mock.calls).toEqual([[7, 4], [7, 4]])
  expect([editor.approved.value, editor.problem.value]).toEqual([true, null])
})

/** Saves the draft, but the first answer gets lost. Like the backend, one key is one draft. */
function losesFirstAnswer() {
  const drafts = new Map<string, SavedCampaign>()
  let calls = 0
  const create = vi.fn<CampaignApi['create']>(async (c, key) => {
    if (!drafts.has(key)) drafts.set(key, saved(1, { ...c, id: 7 + drafts.size }))
    if (++calls === 1) throw new ApiError(0, "the server can't be reached")
    return drafts.get(key)!
  })
  return { drafts, ...start({ create }) }
}

test('saving again after a lost answer makes no second draft', async () => {
  const { drafts, api, editor } = losesFirstAnswer()
  editor.show(campaign)
  await editor.save()
  expect(editor.id.value).toBeNull()
  await editor.save()

  expect([drafts.size, editor.id.value, editor.unsaved.value]).toEqual([1, 7, false])
  expect(api.update).not.toHaveBeenCalled()
})

test('an edit after a lost answer is saved too', async () => {
  const { drafts, api, editor } = losesFirstAnswer()
  editor.show(campaign)
  await editor.save()
  editor.edit({ sms: 'Selam' })
  await editor.save()

  expect(drafts.size).toBe(1)
  expect(api.update).toHaveBeenCalledExactlyOnceWith(7, 1, { ...campaign, sms: 'Selam' })
  expect([editor.unsaved.value, editor.problem.value]).toEqual([false, null])
  editor.edit({ sms: 'Selam!' })
  await editor.save()
  expect(api.update).toHaveBeenLastCalledWith(7, 2, { ...campaign, sms: 'Selam!' })
})

test('after starting over, the same words are another campaign', async () => {
  const { drafts, editor } = losesFirstAnswer()
  editor.show(campaign)
  await editor.save()
  editor.startOver()
  editor.show(campaign)
  await editor.save()

  expect([drafts.size, editor.id.value]).toEqual([2, 8])
})

/** A saved campaign on a server that loses the answer to an edit, before or after saving it. */
async function losesEdit({ arrives }: { arrives: boolean }) {
  let row = saved(4)
  let lost = false
  const update = vi.fn<CampaignApi['update']>(async (_, version, content) => {
    if (version !== row.version) throw new ApiError(409, 'the campaign was changed in the meantime')
    if (lost || arrives) row = saved(version + 1, content)
    if (!lost) {
      lost = true
      throw new ApiError(0, "the server can't be reached")
    }
    return row
  })
  const { api, editor } = start({ update, load: vi.fn(async () => row) })
  await editor.load(7)
  editor.edit({ sms: 'Selam' })
  await editor.save()
  expect(editor.problem.value?.status).toBe(0)
  return { api, editor, row: () => row, change: (changes: Partial<SavedCampaign>) => (row = { ...row, ...changes }) }
}

test('an edit that was saved although its answer got lost is not sent again', async () => {
  const { api, editor, row } = await losesEdit({ arrives: true })
  await editor.save()

  expect([editor.problem.value, editor.unsaved.value, row().version, row().sms]).toEqual([null, false, 5, 'Selam'])
  expect(api.update).toHaveBeenCalledOnce()
})

test('text typed after a lost answer is saved on top of it', async () => {
  const { editor, row } = await losesEdit({ arrives: true })
  editor.edit({ sms: 'Selam!' })
  await editor.save()

  expect([editor.problem.value, editor.unsaved.value, row().version, row().sms]).toEqual([null, false, 6, 'Selam!'])
})

test('an edit that never arrived is sent again', async () => {
  const { editor, row } = await losesEdit({ arrives: false })
  await editor.save()

  expect([editor.problem.value, editor.unsaved.value, row().version, row().sms]).toEqual([null, false, 5, 'Selam'])
})

test('going back to the old text after a lost answer is a change too', async () => {
  const { editor, row } = await losesEdit({ arrives: true })
  editor.edit({ sms: campaign.sms })
  expect(editor.unsaved.value).toBe(true)
  await editor.save()

  expect([editor.unsaved.value, row().version, row().sms]).toEqual([false, 6, campaign.sms])
})

test.each([
  ['other text', { version: 5, sms: 'from another tab' }],
  ['a newer version with the same text', { version: 6 }],
])('after a lost answer, %s from another tab is still not overwritten', async (_, changes) => {
  const { editor, row, change } = await losesEdit({ arrives: true })
  const other = change(changes)
  editor.edit({ sms: 'Selam!' })
  await editor.save()

  expect(editor.problem.value?.status).toBe(409)
  expect([row(), editor.campaign.value?.sms, editor.unsaved.value]).toEqual([other, 'Selam!', true])
})

test('a refused edit is not looked up', async () => {
  const update = vi.fn<CampaignApi['update']>().mockRejectedValueOnce(new ApiError(400, 'x')).mockResolvedValue(saved(5))
  const { api, editor } = start({ update })
  await editor.load(7)
  editor.edit({ sms: 'Selam' })
  await editor.save()
  await editor.save()

  expect(api.load).toHaveBeenCalledOnce()
  expect(update).toHaveBeenCalledTimes(2)
})

test('while the server is still away, saving again stays safe', async () => {
  const { api, editor, row } = await losesEdit({ arrives: true })
  vi.mocked(api.load).mockRejectedValueOnce(new ApiError(0, "the server can't be reached"))
  await editor.save()
  expect(editor.problem.value).toMatchObject({ during: 'save', status: 0 })
  await editor.save()

  expect([editor.problem.value, editor.unsaved.value, row().version]).toEqual([null, false, 5])
})
