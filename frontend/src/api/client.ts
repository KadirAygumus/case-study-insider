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

export function post<Answer>(path: string, body: unknown, expected: z.ZodType<Answer>): Promise<Answer> {
  return send(path, { method: 'POST', ...asJSON(body) }, expected)
}

export function put<Answer>(path: string, body: unknown, expected: z.ZodType<Answer>): Promise<Answer> {
  return send(path, { method: 'PUT', ...asJSON(body) }, expected)
}

function asJSON(body: unknown): RequestInit {
  return { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
}

/** Only returns an answer that has the expected form. */
async function send<Answer>(path: string, request: RequestInit, expected: z.ZodType<Answer>): Promise<Answer> {
  let response: Response
  try {
    response = await fetch('/api' + path, request)
  } catch {
    throw new ApiError(0, unreachable)
  }

  const answer: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    // nginx answers with an HTML page when the API is down.
    const { data } = ErrorAnswer.safeParse(answer)
    throw new ApiError(response.status, data?.error ?? unreachable)
  }

  const checked = expected.safeParse(answer)
  if (!checked.success) {
    // Says which field is wrong, for whoever has to fix it.
    console.error(`unexpected answer from ${path}\n${z.prettifyError(checked.error)}`)
    throw new ApiError(response.status, 'the server sent an unexpected answer')
  }
  return checked.data
}
