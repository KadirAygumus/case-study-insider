import { z } from 'zod'

/** What went wrong, in words the marketer can read. Status 0 means no answer at all. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message)
  }
}

const unreachable = "the server can't be reached"
const ErrorAnswer = z.object({ error: z.string() })

/** Reading takes milliseconds. Without a limit, a page could wait a minute for a server that is gone. */
const readTimeoutMs = 10_000

export function get<Answer>(path: string, expected: z.ZodType<Answer>): Promise<Answer> {
  return send(path, { method: 'GET', signal: AbortSignal.timeout(readTimeoutMs) }, expected)
}

export function post<Answer>(path: string, body: unknown, expected: z.ZodType<Answer>, headers: Record<string, string> = {}): Promise<Answer> {
  const request = asJSON(body)
  return send(path, { method: 'POST', ...request, headers: { ...request.headers, ...headers } }, expected)
}

export function put<Answer>(path: string, body: unknown, expected: z.ZodType<Answer>): Promise<Answer> {
  return send(path, { method: 'PUT', ...asJSON(body) }, expected)
}

/**
 * Reads an answer that has one JSON object on each line, and gives every line on as soon
 * as it is there. Stopping to read also cancels the request.
 */
export async function* stream<Line>(path: string, body: unknown, expected: z.ZodType<Line>, signal: AbortSignal): AsyncGenerator<Line> {
  const { headers, ...request } = asJSON(body)
  const response = await fetchOK(path, { method: 'POST', headers: { ...headers, Accept: 'application/x-ndjson' }, ...request, signal })
  if (!response.body) return

  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
  let unfinished = ''
  try {
    while (true) {
      const { done, value } = await reader.read().catch(() => {
        throw new ApiError(0, unreachable)
      })
      const lines = (unfinished + (value ?? '')).split('\n')
      unfinished = done ? '' : lines.pop()!
      for (const line of lines) if (line) yield check(path, response.status, parse(line), expected)
      if (done) return
    }
  } finally {
    // Fails when the connection is already gone, which is fine here.
    reader.cancel().catch(() => {})
  }
}

function parse(line: string): unknown {
  try {
    return JSON.parse(line)
  } catch {
    return null
  }
}

function asJSON(body: unknown) {
  return { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
}

async function send<Answer>(path: string, request: RequestInit, expected: z.ZodType<Answer>): Promise<Answer> {
  const response = await fetchOK(path, request)
  return check(path, response.status, await response.json().catch(() => null), expected)
}

async function fetchOK(path: string, request: RequestInit): Promise<Response> {
  let response: Response
  try {
    response = await fetch('/api' + path, request)
  } catch {
    throw new ApiError(0, unreachable)
  }

  if (!response.ok) {
    // nginx answers with an HTML page when the API is down.
    const { data } = ErrorAnswer.safeParse(await response.json().catch(() => null))
    throw new ApiError(response.status, data?.error ?? unreachable)
  }
  return response
}

/** Only returns an answer that has the expected form. */
function check<Answer>(path: string, status: number, answer: unknown, expected: z.ZodType<Answer>): Answer {
  const checked = expected.safeParse(answer)
  if (!checked.success) {
    // Says which field is wrong, for whoever has to fix it.
    console.error(`unexpected answer from ${path}\n${z.prettifyError(checked.error)}`)
    throw new ApiError(status, 'the server sent an unexpected answer')
  }
  return checked.data
}
