import { expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'
import type { Campaign } from '@/api/types'

import type { Compose, ComposeAnswer, Proposal } from './api'
import { useConversation } from './conversation'

const campaign: Campaign = {
  rule: { conditions: [{ field: 'city', op: 'in', values: ['İstanbul'], days: 0 }] },
  channels: 'sms_only',
  sms: 'Merhaba',
  email_subject: '',
  email_body: '',
}
const proposal: Proposal = { ...campaign, notes: ['a note'], reach: { matched: 187, sms: 128, email: 144, both: 103 } }

const asks = (question: string): ComposeAnswer => ({ llm: 'mock', question, proposal: null })
const proposes = (changes: Partial<Proposal> = {}): ComposeAnswer => ({ llm: 'mock', question: '', proposal: { ...proposal, ...changes } })

/** Answers in this order. An error is thrown instead. A proposal becomes the campaign on the screen. */
function start(...answers: (ComposeAnswer | Error)[]) {
  const screen: { campaign: Campaign | null } = { campaign: null }
  const compose = vi.fn<Compose>(async () => {
    const next = answers.shift()
    if (!next || next instanceof Error) throw next ?? new Error('no answer left')
    return next
  })
  const onProposal = vi.fn(() => void (screen.campaign = campaign))
  return { screen, compose, onProposal, chat: useConversation({ campaign: () => screen.campaign, onProposal }, compose) }
}

test('a request becomes a proposal', async () => {
  const { compose, chat, onProposal } = start(proposes())
  await chat.send('  İndirim gönder ')

  expect(compose).toHaveBeenCalledWith({ request: 'İndirim gönder', answers: [], campaign: null })
  expect(onProposal).toHaveBeenCalledExactlyOnceWith(proposal)
  expect(chat.llm.value).toBe('mock')
  expect(chat.messages.value).toEqual([
    { from: 'marketer', text: 'İndirim gönder' },
    { from: 'assistant', text: 'Your campaign is ready. 187 people match.' },
  ])
})

test('answers go along with the request and the questions so far', async () => {
  const { compose, chat, onProposal } = start(asks('Hangi kanal?'), asks('Kaç gün?'), proposes())
  await chat.send('İndirim gönder')
  expect(chat.messages.value.at(-1)).toEqual({ from: 'assistant', text: 'Hangi kanal?' })
  await chat.send('SMS')
  expect(onProposal).not.toHaveBeenCalled()
  await chat.send('30')

  expect(compose).toHaveBeenLastCalledWith({
    request: 'İndirim gönder',
    answers: [{ question: 'Hangi kanal?', answer: 'SMS' }, { question: 'Kaç gün?', answer: '30' }],
    campaign: null,
  })
})

test('the next message changes the campaign on the screen, with the edits of the marketer', async () => {
  const { screen, compose, chat } = start(asks('Hangi kanal?'), proposes(), proposes())
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  screen.campaign = { ...campaign, sms: 'my own words' }
  await chat.send('Daha kısa yap')

  expect(compose).toHaveBeenLastCalledWith({ request: 'Daha kısa yap', answers: [], campaign: { ...campaign, sms: 'my own words' } })
  expect(chat.messages.value.at(-1)?.text).toBe('Your campaign is updated. 187 people match.')
})

test('an answer about a change also sends the latest edits', async () => {
  const { screen, compose, chat } = start(asks('Hangi şehir?'), proposes())
  screen.campaign = campaign
  await chat.send('Şehir ekle')
  screen.campaign = { ...campaign, sms: 'edited while the question was open' }
  await chat.send('Ankara')

  expect(compose).toHaveBeenLastCalledWith({
    request: 'Şehir ekle',
    answers: [{ question: 'Hangi şehir?', answer: 'Ankara' }],
    campaign: { ...campaign, sms: 'edited while the question was open' },
  })
})

test('trying again after an error sends the same words', async () => {
  const { compose, chat, onProposal } = start(asks('Hangi kanal?'), new ApiError(502, "the assistant can't be reached"), proposes())
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  expect(chat.problem.value).toEqual({ message: "the assistant can't be reached", canRetry: true })
  expect(chat.busy.value).toBe(false)
  await chat.retry()

  expect(compose.mock.calls[2]).toEqual(compose.mock.calls[1])
  expect(chat.problem.value).toBeNull()
  expect(onProposal).toHaveBeenCalledOnce()
  expect(chat.messages.value.filter((m) => m.text === 'SMS')).toHaveLength(1)
})

test('after an error, another message still answers the open question', async () => {
  const { compose, chat } = start(asks('Hangi kanal?'), new ApiError(502, 'x'), proposes())
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  await chat.send('E-posta')

  expect(compose).toHaveBeenLastCalledWith({ request: 'İndirim gönder', answers: [{ question: 'Hangi kanal?', answer: 'E-posta' }], campaign: null })
})

test("a refused request can't be repeated, only written differently", async () => {
  const { compose, chat } = start(new ApiError(400, 'request is too long'))
  await chat.send('x')
  expect(chat.problem.value).toEqual({ message: 'request is too long', canRetry: false })
  await chat.retry()

  expect(compose).toHaveBeenCalledTimes(1)
})

test('sends nothing while it waits, and no empty message', async () => {
  let finish = (_: ComposeAnswer) => {}
  const compose = vi.fn<Compose>(() => new Promise((resolve) => (finish = resolve)))
  const chat = useConversation({ campaign: () => null, onProposal: () => {} }, compose)
  await chat.send('   ')
  const first = chat.send('one')
  expect(chat.busy.value).toBe(true)
  await chat.send('two')
  chat.startOver()
  finish(proposes())
  await first

  expect(compose).toHaveBeenCalledTimes(1)
  expect(chat.messages.value).toHaveLength(2)
})

test('starting over forgets the messages, the question and the error', async () => {
  const { compose, chat } = start(asks('Hangi şehir?'), new ApiError(502, 'x'), proposes())
  await chat.send('b')
  await chat.send('c')
  chat.startOver()
  expect([chat.messages.value, chat.problem.value]).toEqual([[], null])
  await chat.send('new')

  expect(compose).toHaveBeenLastCalledWith({ request: 'new', answers: [], campaign: null })
})
