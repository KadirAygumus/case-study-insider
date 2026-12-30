import { expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'

import type { Compose, ComposeAnswer, Proposal } from './api'
import { useConversation } from './conversation'

const proposal: Proposal = {
  rule: { conditions: [{ field: 'city', op: 'in', values: ['İstanbul'], days: 0 }] },
  channels: 'sms_only',
  sms: 'Merhaba',
  email_subject: '',
  email_body: '',
  notes: ['a note'],
  reach: { matched: 187, sms: 128, email: 144, both: 103 },
}
const { notes: _notes, reach: _reach, ...campaign } = proposal

const asks = (question: string): ComposeAnswer => ({ llm: 'mock', question, proposal: null })
const proposes = (changes: Partial<Proposal> = {}): ComposeAnswer => ({ llm: 'mock', question: '', proposal: { ...proposal, ...changes } })

/** Answers in this order. An error is thrown instead. */
function start(...answers: (ComposeAnswer | Error)[]) {
  const compose = vi.fn<Compose>(async () => {
    const next = answers.shift()
    if (!next || next instanceof Error) throw next ?? new Error('no answer left')
    return next
  })
  return { compose, chat: useConversation(compose) }
}

test('a request becomes a proposal', async () => {
  const { compose, chat } = start(proposes())
  await chat.send('  İndirim gönder ')

  expect(compose).toHaveBeenCalledWith({ request: 'İndirim gönder', answers: [], campaign: null })
  expect(chat.proposal.value).toEqual(proposal)
  expect(chat.llm.value).toBe('mock')
  expect(chat.messages.value).toEqual([
    { from: 'marketer', text: 'İndirim gönder' },
    { from: 'assistant', text: 'Your campaign is ready. 187 people match.' },
  ])
})

test('answers go along with the request and the questions so far', async () => {
  const { compose, chat } = start(asks('Hangi kanal?'), asks('Kaç gün?'), proposes())
  await chat.send('İndirim gönder')
  expect(chat.messages.value.at(-1)).toEqual({ from: 'assistant', text: 'Hangi kanal?' })
  await chat.send('SMS')
  await chat.send('30')

  expect(compose).toHaveBeenLastCalledWith({
    request: 'İndirim gönder',
    answers: [{ question: 'Hangi kanal?', answer: 'SMS' }, { question: 'Kaç gün?', answer: '30' }],
    campaign: null,
  })
})

test('after a proposal, the next message changes that campaign', async () => {
  const { compose, chat } = start(asks('Hangi kanal?'), proposes(), proposes({ sms: 'Selam' }))
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  await chat.send('Daha kısa yap')

  // The backend refuses fields it doesn't know, such as the notes.
  expect(compose).toHaveBeenLastCalledWith({ request: 'Daha kısa yap', answers: [], campaign })
  expect(chat.proposal.value?.sms).toBe('Selam')
})

test('a question about a change keeps the campaign on the screen', async () => {
  const { compose, chat } = start(proposes(), asks('Hangi şehir?'), proposes())
  await chat.send('İndirim gönder')
  await chat.send('Şehir ekle')
  expect(chat.proposal.value).toEqual(proposal)
  await chat.send('Ankara')

  expect(compose).toHaveBeenLastCalledWith({ request: 'Şehir ekle', answers: [{ question: 'Hangi şehir?', answer: 'Ankara' }], campaign })
})

test('trying again after an error sends the same thing', async () => {
  const { compose, chat } = start(asks('Hangi kanal?'), new ApiError(502, "the assistant can't be reached"), proposes())
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  expect(chat.problem.value).toEqual({ message: "the assistant can't be reached", canRetry: true })
  expect(chat.busy.value).toBe(false)
  await chat.retry()

  expect(compose.mock.calls[2]).toEqual(compose.mock.calls[1])
  expect(chat.problem.value).toBeNull()
  expect(chat.proposal.value).toEqual(proposal)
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
  const chat = useConversation(compose)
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

test('starting over forgets the question, the campaign and the error', async () => {
  const { compose, chat } = start(proposes(), asks('Hangi şehir?'), new ApiError(502, 'x'), proposes())
  await chat.send('a')
  await chat.send('b')
  await chat.send('c')
  chat.startOver()
  expect([chat.messages.value, chat.proposal.value, chat.problem.value]).toEqual([[], null, null])
  await chat.send('new')

  expect(compose).toHaveBeenLastCalledWith({ request: 'new', answers: [], campaign: null })
})
