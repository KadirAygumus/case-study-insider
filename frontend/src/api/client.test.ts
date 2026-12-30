import { afterEach, expect, test, vi } from 'vitest'
import { z } from 'zod'

import { ApiError, post } from './client'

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
