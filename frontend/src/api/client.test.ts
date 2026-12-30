import { afterEach, expect, test, vi } from 'vitest'
import { z } from 'zod'

import { ApiError, get, post, put, stream } from './client'

const Count = z.object({ matched: z.number() })

const answer = (body: string, status = 200) =>
  vi.stubGlobal('fetch', vi.fn(async () => new Response(body, { status })))

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

test('sends JSON to the API and returns its answer', async () => {
  answer('{"matched":187}')

  expect(await post('/segments/preview', { conditions: [] }, Count)).toEqual({ matched: 187 })
  expect(fetch).toHaveBeenCalledWith('/api/segments/preview', expect.objectContaining({ method: 'POST', body: '{"conditions":[]}' }))
})

test('can send extra headers', async () => {
  answer('{"matched":187}')
  await post('/x', {}, Count, { 'Idempotency-Key': 'key-1' })

  expect(vi.mocked(fetch).mock.lastCall?.[1]?.headers).toEqual({ 'Content-Type': 'application/json', 'Idempotency-Key': 'key-1' })
})

test('reads without a body and replaces with PUT', async () => {
  answer('{"matched":187}')
  await get('/campaigns/1', Count)
  await put('/campaigns/1', { version: 1 }, Count)

  expect(vi.mocked(fetch).mock.calls).toEqual([
    ['/api/campaigns/1', { method: 'GET', signal: expect.any(AbortSignal) }],
    ['/api/campaigns/1', expect.objectContaining({ method: 'PUT', body: '{"version":1}' })],
  ])
})

test('gives up on reading when no answer comes', async () => {
  const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(AbortSignal.abort())
  vi.stubGlobal('fetch', vi.fn(async (_: string, { signal }: RequestInit) => signal?.throwIfAborted()))

  await expect(get('/campaigns/1', Count)).rejects.toMatchObject({ status: 0, message: "the server can't be reached" })
  expect(timeout).toHaveBeenCalledWith(10_000)
  timeout.mockRestore()
})

test("an error has the API's own words", async () => {
  answer('{"error":"request is empty"}', 400)

  await expect(post('/x', {}, Count)).rejects.toEqual(new ApiError(400, 'request is empty'))
})

test('an error page from nginx means that the server is unreachable', async () => {
  answer('<html>502 Bad Gateway</html>', 502)

  await expect(post('/x', {}, Count)).rejects.toEqual(new ApiError(502, "the server can't be reached"))
})

test('so does a dropped connection', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))

  await expect(post('/x', {}, Count)).rejects.toEqual(new ApiError(0, "the server can't be reached"))
})

test.each(['{"count":187}', '{"matched":"187"}', 'null', '<html>'])('refuses the unexpected answer %s', async (body) => {
  const log = vi.spyOn(console, 'error').mockImplementation(() => {})
  answer(body)

  await expect(post('/x', {}, Count)).rejects.toEqual(new ApiError(200, 'the server sent an unexpected answer'))
  expect(log).toHaveBeenCalledOnce()
})

/** An answer that arrives in these parts. An error drops the connection, and "open" keeps it waiting. */
function arrivesIn(...parts: (Uint8Array | string | Error)[]) {
  const cancelled = vi.fn()
  const body = new ReadableStream<Uint8Array>({
    pull(controller) {
      const part = parts.shift()
      if (part instanceof Error) controller.error(part)
      else if (part === undefined) controller.close()
      else if (part === 'open') return new Promise<void>(() => {})
      else controller.enqueue(typeof part === 'string' ? new TextEncoder().encode(part) : part)
    },
    cancel: cancelled,
  })
  vi.stubGlobal('fetch', vi.fn(async () => new Response(body)))
  return cancelled
}

const Word = z.object({ word: z.string() })

async function read(signal = new AbortController().signal) {
  const words: string[] = []
  for await (const { word } of stream('/x', {}, Word, signal)) words.push(word)
  return words
}

test('reads line by line, wherever the connection cuts them', async () => {
  const bytes = new TextEncoder().encode('{"word":"şu 😀"}\n{"word":"iki"}\n')
  for (let cut = 0; cut <= bytes.length; cut++) {
    arrivesIn(bytes.slice(0, cut), bytes.slice(cut))
    expect(await read()).toEqual(['şu 😀', 'iki'])
  }
})

test('gives a line on before the next one arrives', async () => {
  const cancelled = arrivesIn('{"word":"bir"}\n', 'open')
  for await (const { word } of stream('/x', {}, Word, new AbortController().signal)) {
    expect(word).toBe('bir')
    break
  }
  // Nobody reads the rest, so the server can stop.
  await vi.waitFor(() => expect(cancelled).toHaveBeenCalledOnce())
})

test('asks for lines and can be cancelled', async () => {
  arrivesIn()
  const { signal } = new AbortController()
  await read(signal)

  expect(fetch).toHaveBeenCalledWith('/api/x', {
    method: 'POST',
    body: '{}',
    headers: { 'Content-Type': 'application/json', Accept: 'application/x-ndjson' },
    signal,
  })
})

test('a stream fails like any other request', async () => {
  answer('{"error":"request is empty"}', 400)
  await expect(read()).rejects.toEqual(new ApiError(400, 'request is empty'))

  arrivesIn('{"word":"bir"}\n', new TypeError('network error'))
  await expect(read()).rejects.toEqual(new ApiError(0, "the server can't be reached"))
})

test.each(['{"wrong":1}\n', '{"word":"bi'])('refuses the unexpected line %s', async (line) => {
  vi.spyOn(console, 'error').mockImplementation(() => {})
  arrivesIn(line)
  await expect(read()).rejects.toEqual(new ApiError(200, 'the server sent an unexpected answer'))
})
