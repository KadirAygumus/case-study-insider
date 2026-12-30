import { expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'
import type { Campaign } from '@/api/types'

import type { Compose, ComposeAnswer, Proposal, Update } from './api'
import type { Message } from './chats'
import { useConversation } from './conversation'

const campaign: Campaign = {
  rule: { conditions: [{ field: 'city', op: 'in', values: ['İstanbul'], days: 0 }] },
  channels: 'sms_only',
  sms: 'Merhaba',
  email_subject: '',
  email_body: '',
}
const proposal: Proposal = { ...campaign, notes: ['a note'], reply: 'Kampanyan hazır.', reach: { matched: 187, sms: 128, email: 144, both: 103 } }

const asks = (question: string): ComposeAnswer => ({ llm: 'mock', question, proposal: null, suspicious: false })
const proposes = (changes: Partial<Proposal> = {}): ComposeAnswer => ({ llm: 'mock', question: '', proposal: { ...proposal, ...changes }, suspicious: false })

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

  expect(compose.mock.lastCall?.[0]).toEqual({ request: 'İndirim gönder', answers: [], campaign: null })
  expect(onProposal).toHaveBeenCalledExactlyOnceWith(proposal)
  expect(chat.llm.value).toBe('mock')
  expect(chat.messages.value).toEqual([
    { from: 'marketer', text: 'İndirim gönder' },
    { from: 'assistant', text: 'Kampanyan hazır.' },
  ])
})

test('answers go along with the request and the questions so far', async () => {
  const { compose, chat, onProposal } = start(asks('Hangi kanal?'), asks('Kaç gün?'), proposes())
  await chat.send('İndirim gönder')
  expect(chat.messages.value.at(-1)).toEqual({ from: 'assistant', text: 'Hangi kanal?', question: true })
  await chat.send('SMS')
  expect(onProposal).not.toHaveBeenCalled()
  await chat.send('30')

  expect(compose.mock.lastCall?.[0]).toEqual({
    request: 'İndirim gönder',
    answers: [{ question: 'Hangi kanal?', answer: 'SMS' }, { question: 'Kaç gün?', answer: '30' }],
    campaign: null,
  })
})

test('the next message changes the campaign on the screen, with the edits of the marketer', async () => {
  const { screen, compose, chat } = start(asks('Hangi kanal?'), proposes(), proposes({ reply: 'Metinleri kısalttım.' }))
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  screen.campaign = { ...campaign, sms: 'my own words' }
  await chat.send('Daha kısa yap')

  expect(compose.mock.lastCall?.[0]).toEqual({ request: 'Daha kısa yap', answers: [], campaign: { ...campaign, sms: 'my own words' } })
  expect(chat.messages.value.at(-1)?.text).toBe('Metinleri kısalttım.')
})

test('an answer about a change also sends the latest edits', async () => {
  const { screen, compose, chat } = start(asks('Hangi şehir?'), proposes())
  screen.campaign = campaign
  await chat.send('Şehir ekle')
  screen.campaign = { ...campaign, sms: 'edited while the question was open' }
  await chat.send('Ankara')

  expect(compose.mock.lastCall?.[0]).toEqual({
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

  expect(compose.mock.calls[2]?.[0]).toEqual(compose.mock.calls[1]?.[0])
  expect(chat.problem.value).toBeNull()
  expect(onProposal).toHaveBeenCalledOnce()
  expect(chat.messages.value.filter((m) => m.text === 'SMS')).toHaveLength(1)
})

test('after an error, another message still answers the open question', async () => {
  const { compose, chat } = start(asks('Hangi kanal?'), new ApiError(502, 'x'), proposes())
  await chat.send('İndirim gönder')
  await chat.send('SMS')
  await chat.send('E-posta')

  expect(compose.mock.lastCall?.[0]).toEqual({ request: 'İndirim gönder', answers: [{ question: 'Hangi kanal?', answer: 'E-posta' }], campaign: null })
})

test("a refused request can't be repeated, only written differently", async () => {
  const { compose, chat } = start(new ApiError(400, 'request is too long'))
  await chat.send('x')
  expect(chat.problem.value).toEqual({ message: 'request is too long', canRetry: false })
  await chat.retry()

  expect(compose).toHaveBeenCalledTimes(1)
})

/** An AI that is busy until the test lets it answer. Like the real one, it fails when it is cancelled. */
function startSlow(campaignOnScreen: Campaign | null = null) {
  const calls: { show: (update: Update) => void; signal: AbortSignal; finish: (answer: ComposeAnswer) => void }[] = []
  const compose = vi.fn<Compose>((_, show, signal) => {
    return new Promise((finish, fail) => {
      calls.push({ show, signal, finish })
      signal.addEventListener('abort', () => fail(new ApiError(0, "the server can't be reached")))
    })
  })
  const onProposal = vi.fn()
  return { calls, compose, onProposal, chat: useConversation({ campaign: () => campaignOnScreen, onProposal }, compose) }
}
const writing: Update = { type: 'writing', texts: { sms: 'Mer', email_subject: '', email_body: '' } }

test('sends no empty message', async () => {
  const { compose, chat } = startSlow()
  await chat.send('   ')

  expect(compose).not.toHaveBeenCalled()
  expect(chat.busy.value).toBe(false)
})

test('shows what the AI is doing until the answer is there', async () => {
  const { calls, chat, onProposal } = startSlow()
  const sent = chat.send('one')
  expect([chat.busy.value, chat.update.value]).toEqual([true, { type: 'thinking' }])
  calls[0]!.show(writing)
  expect(chat.update.value).toEqual(writing)
  // Only the checked campaign at the end goes to the editor.
  expect(onProposal).not.toHaveBeenCalled()
  calls[0]!.finish(proposes())
  await sent

  expect([chat.busy.value, chat.update.value]).toEqual([false, null])
  expect(onProposal).toHaveBeenCalledOnce()
})

test('stopping cancels the request and is no error', async () => {
  const { calls, chat, onProposal } = startSlow()
  const sent = chat.send('one')
  calls[0]!.show(writing)
  chat.stop()
  expect(calls[0]!.signal.aborted).toBe(true)
  await sent

  expect([chat.busy.value, chat.update.value, chat.problem.value]).toEqual([false, null, null])
  expect(chat.messages.value).toEqual([{ from: 'marketer', text: 'one', unanswered: 'stopped' }])
  expect(onProposal).not.toHaveBeenCalled()
})

test('stopping without a request changes nothing', async () => {
  const { chat } = start(asks('Hangi kanal?'))
  await chat.send('one')
  chat.stop()

  expect(chat.messages.value).toEqual([{ from: 'marketer', text: 'one' }, { from: 'assistant', text: 'Hangi kanal?', question: true }])
})

test('a new message takes the place of the running one', async () => {
  const { calls, compose, chat, onProposal } = startSlow()
  const first = chat.send('one')
  const second = chat.send('two')
  expect([calls[0]!.signal.aborted, calls[1]!.signal.aborted]).toEqual([true, false])
  await first
  // What still arrives from the first one is ignored.
  calls[0]!.show(writing)
  expect([chat.busy.value, chat.update.value]).toEqual([true, { type: 'thinking' }])
  calls[1]!.finish(proposes())
  await second

  expect(compose.mock.lastCall?.[0].request).toBe('two')
  expect(onProposal).toHaveBeenCalledOnce()
  expect(chat.messages.value.map((m) => [m.text, m.unanswered])).toEqual([
    ['one', 'stopped'],
    ['two', undefined],
    ['Kampanyan hazır.', undefined],
  ])
})

test('an answer that comes in spite of stopping is ignored', async () => {
  let finish = (_: ComposeAnswer) => {}
  const onProposal = vi.fn()
  const chat = useConversation({ campaign: () => null, onProposal }, () => new Promise((resolve) => (finish = resolve)))
  const sent = chat.send('one')
  chat.stop()
  finish(proposes())
  await sent

  expect(onProposal).not.toHaveBeenCalled()
  expect(chat.messages.value).toHaveLength(1)
})

test('after stopping, the next message still answers the open question', async () => {
  const { calls, compose, chat } = startSlow()
  const sent = chat.send('one')
  calls[0]!.finish(asks('Hangi kanal?'))
  await sent
  void chat.send('SMS')
  chat.stop()
  void chat.send('E-posta')

  expect(compose.mock.lastCall?.[0]).toEqual({ request: 'one', answers: [{ question: 'Hangi kanal?', answer: 'E-posta' }], campaign: null })
})

test("can't start over while the AI works", () => {
  const { chat } = startSlow()
  void chat.send('one')
  chat.startOver()

  expect(chat.messages.value).toHaveLength(1)
})

test('starting over forgets the messages, the question and the error', async () => {
  const { compose, chat } = start(asks('Hangi şehir?'), new ApiError(502, 'x'), proposes())
  await chat.send('b')
  await chat.send('c')
  chat.startOver()
  expect([chat.messages.value, chat.problem.value]).toEqual([[], null])
  await chat.send('new')

  expect(compose.mock.lastCall?.[0]).toEqual({ request: 'new', answers: [], campaign: null })
})

test('a failed message is marked when the marketer writes something else', async () => {
  const { chat } = start(new ApiError(502, 'x'), new ApiError(400, 'request is too long'), proposes())
  await chat.send('one')
  // The error with "Try again" is still there, so it isn't lost yet.
  expect(chat.messages.value).toEqual([{ from: 'marketer', text: 'one' }])
  await chat.send('two')
  await chat.send('three')

  expect(chat.messages.value.map((m) => [m.text, m.unanswered])).toEqual([
    ['one', 'failed'],
    ['two', 'failed'],
    ['three', undefined],
    ['Kampanyan hazır.', undefined],
  ])
})

test('a message that worked the second time has no mark', async () => {
  const { chat } = start(new ApiError(502, 'x'), asks('Hangi kanal?'), proposes())
  await chat.send('one')
  await chat.retry()
  await chat.send('SMS')

  expect(chat.messages.value.map((m) => m.unanswered)).toEqual([undefined, undefined, undefined, undefined])
})

test('without a reply from the AI, the page says itself that the campaign is ready', async () => {
  const { chat } = start(proposes({ reply: ' ' }), proposes({ reply: '' }))
  await chat.send('one')
  await chat.send('two')

  expect(chat.messages.value.filter((m) => m.from === 'assistant').map((m) => m.text)).toEqual([
    'Your campaign is ready. 187 people match.',
    'Your campaign is updated. 187 people match.',
  ])
})

test('a saved chat goes on with its open question', async () => {
  const before = start(asks('Hangi kanal?'), asks('Kaç gün?'))
  await before.chat.send('Bir şey')
  before.chat.startOver()
  before.compose.mockResolvedValueOnce(proposes()).mockResolvedValueOnce(asks('Hangi kanal?')).mockResolvedValueOnce(asks('Kaç gün?'))
  await before.chat.send('İlk kampanya')
  await before.chat.send('İndirim gönder')
  await before.chat.send('SMS')
  const saved: Message[] = JSON.parse(JSON.stringify(before.chat.messages.value))

  const { compose, chat } = start(proposes())
  chat.load(saved)
  await chat.send('30')

  expect(compose.mock.lastCall?.[0]).toEqual({
    request: 'İndirim gönder',
    answers: [{ question: 'Hangi kanal?', answer: 'SMS' }, { question: 'Kaç gün?', answer: '30' }],
    campaign: null,
  })
})

test('a message whose answer never came is marked when the chat is opened again', async () => {
  const { compose, chat } = start(proposes())
  chat.load([{ from: 'marketer', text: 'one' }, { from: 'assistant', text: 'Hangi kanal?', question: true }, { from: 'marketer', text: 'SMS' }])
  expect(chat.messages.value.at(-1)?.unanswered).toBe('failed')
  await chat.send('E-posta')

  expect(compose.mock.lastCall?.[0]).toEqual({ request: 'one', answers: [{ question: 'Hangi kanal?', answer: 'E-posta' }], campaign: null })
})

test('marks the answer to a suspicious request, and only that one', async () => {
  const { chat } = start({ ...asks('Hangi kanal?'), suspicious: true }, { ...proposes(), suspicious: true }, proposes())
  for (const text of ['one', 'two', 'three']) await chat.send(text)

  expect(chat.messages.value.map((m) => m.suspicious)).toEqual([undefined, true, undefined, true, undefined, undefined])
})
