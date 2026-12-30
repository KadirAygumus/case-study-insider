import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import type { Progress } from './api'
import { useProgress } from './progress'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

const answer = (finished: boolean): Progress => ({ finished, channels: [] })

/** Lets the given time pass, and every answer that arrives in it. */
const pass = (ms: number) => vi.advanceTimersByTimeAsync(ms)

test('asks every second until everything is finished', async () => {
  const load = vi.fn().mockResolvedValueOnce(answer(false)).mockResolvedValueOnce(answer(false)).mockResolvedValue(answer(true))
  const delivery = useProgress(load)
  delivery.follow(7)
  await pass(0)
  expect(load).toHaveBeenCalledExactlyOnceWith(7)
  expect(delivery.progress.value).toEqual(answer(false))
  await pass(999)
  expect(load).toHaveBeenCalledTimes(1)
  await pass(1001)
  expect(delivery.progress.value).toEqual(answer(true))
  await pass(60_000)

  expect(load).toHaveBeenCalledTimes(3)
})

test('never asks again before the last answer has arrived', async () => {
  const load = vi.fn((_: number) => new Promise<Progress>(() => {}))
  useProgress(load).follow(7)
  await pass(60_000)

  expect(load).toHaveBeenCalledOnce()
})

test('keeps the last numbers when the connection drops, and continues later', async () => {
  const load = vi.fn().mockResolvedValueOnce(answer(false)).mockRejectedValueOnce(new Error('x')).mockResolvedValue(answer(true))
  const delivery = useProgress(load)
  delivery.follow(7)
  await pass(1000)
  expect([delivery.progress.value, delivery.lost.value]).toEqual([answer(false), true])
  await pass(5000)

  expect([delivery.progress.value, delivery.lost.value]).toEqual([answer(true), false])
})

test('stops asking when another campaign is opened, and ignores the old answer', async () => {
  let finish = (_: Progress) => {}
  const load = vi.fn((_: number) => new Promise<Progress>((resolve) => (finish = resolve)))
  const delivery = useProgress(load)
  delivery.follow(7)
  delivery.stop()
  finish(answer(false))
  await pass(60_000)
  expect(delivery.progress.value).toBeNull()
  expect(load).toHaveBeenCalledOnce()
})

test('stops between two questions and forgets the numbers', async () => {
  const load = vi.fn().mockResolvedValue(answer(false))
  const delivery = useProgress(load)
  delivery.follow(7)
  await pass(0)
  delivery.stop()
  await pass(60_000)

  expect(load).toHaveBeenCalledOnce()
  expect(delivery.progress.value).toBeNull()
})

test('can ask less often', async () => {
  const load = vi.fn(async () => answer(false))
  useProgress(load, 2000).follow()
  await pass(1999)
  expect(load).toHaveBeenCalledTimes(1)
  await pass(1)
  expect(load).toHaveBeenCalledTimes(2)
})
