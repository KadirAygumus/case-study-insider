import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { ApiError } from '@/api/client'

import type { Message, SavedChat } from './chats'
import { useHistory } from './history'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

const said = (...texts: string[]): Message[] => texts.map((text) => ({ from: 'marketer', text }))
const content = (...texts: string[]) => ({ campaign_id: null, messages: said(...texts) })
const pass = (ms: number) => vi.advanceTimersByTimeAsync(ms)

test('saves the whole chat under one id, with its campaign', async () => {
  const save = vi.fn().mockResolvedValue(null)
  const history = useHistory(save)
  history.keep(content('a'))
  expect(history.unsaved.value).toBe(true)
  await pass(0)
  history.keep({ campaign_id: 12, messages: said('a', 'b') })
  await pass(0)

  const id = history.id.value
  expect(id).toMatch(/^[0-9a-f]{32}$/)
  expect(save.mock.calls).toEqual([[{ id, ...content('a') }], [{ id, campaign_id: 12, messages: said('a', 'b') }]])
  expect(history.unsaved.value).toBe(false)
})

test('waits for a running save and then only sends the newest chat', async () => {
  const finish: (() => void)[] = []
  const save = vi.fn((_: SavedChat) => new Promise<void>((resolve) => finish.push(resolve)))
  const history = useHistory(save)
  history.keep(content('a'))
  history.keep(content('a', 'b'))
  history.keep(content('a', 'b', 'c'))
  await pass(0)
  expect(save).toHaveBeenCalledOnce()
  finish[0]!()
  await pass(0)
  finish[1]!()
  await pass(0)

  expect(save.mock.calls.map(([chat]) => chat.messages.length)).toEqual([1, 3])
  expect(history.unsaved.value).toBe(false)
})

test('tries again by itself after a lost connection', async () => {
  const save = vi.fn().mockRejectedValueOnce(new ApiError(0, 'x')).mockResolvedValue(null)
  const history = useHistory(save)
  history.keep(content('a'))
  await pass(0)
  expect([history.saveFailed.value, history.unsaved.value]).toEqual([true, true])
  await pass(5000)

  expect(save).toHaveBeenCalledTimes(2)
  expect([history.saveFailed.value, history.unsaved.value]).toEqual([false, false])
})

test("doesn't repeat a chat that the backend refused", async () => {
  const save = vi.fn().mockRejectedValue(new ApiError(413, 'too large'))
  const history = useHistory(save)
  history.keep(content('a'))
  await pass(60_000)

  expect(save).toHaveBeenCalledOnce()
  expect(history.saveFailed.value).toBe(true)
})

test('starting over still saves the old chat, and begins a new one', async () => {
  const save = vi.fn().mockRejectedValueOnce(new ApiError(0, 'x')).mockResolvedValue(null)
  const history = useHistory(save)
  const old = history.id.value
  history.keep(content('old'))
  await pass(0)
  history.startOver()
  history.keep(content('new'))
  await pass(5000)

  expect(save.mock.calls.slice(1).map(([chat]) => [chat.id, chat.messages[0].text])).toEqual([[old, 'old'], [history.id.value, 'new']])
  expect(history.id.value).not.toBe(old)
})

test('an opened chat goes on under its id and is only saved after a change', async () => {
  const save = vi.fn().mockResolvedValue(null)
  const history = useHistory(save)
  const chat: SavedChat = { id: 'abc', campaign_id: 12, messages: said('a') }
  expect(await history.open(async () => chat)).toEqual(chat)
  history.keep({ campaign_id: 12, messages: said('a') })
  expect(save).not.toHaveBeenCalled()
  history.keep({ campaign_id: 12, messages: said('a', 'b') })

  expect(save.mock.lastCall?.[0].id).toBe('abc')
})

test("says when a chat can't be opened, and whether trying again can help", async () => {
  const history = useHistory(vi.fn().mockResolvedValue(null))
  await history.open(() => Promise.reject(new ApiError(0, "the server can't be reached")))
  expect(history.problem.value).toEqual({ message: "the server can't be reached", canRetry: true })
  await history.open(() => Promise.reject(new ApiError(404, 'chat not found')))
  expect(history.problem.value?.canRetry).toBe(false)
  // The marketer started a new chat instead.
  history.keep(content('a'))
  expect(history.problem.value).toBeNull()
  expect(await history.open(async () => null)).toBeNull()
  expect(history.problem.value).toBeNull()
})
