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

/** Sends the body as JSON, and only returns an answer that has the expected form. */
export async function post<Answer>(path: string, body: unknown, expected: z.ZodType<Answer>): Promise<Answer> {
  let response: Response
  try {
    response = await fetch('/api' + path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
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
