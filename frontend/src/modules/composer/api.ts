import { z } from 'zod'

import { ApiError, stream } from '@/api/client'
import { Campaign, Reach, Texts } from '@/api/types'

/** Everything the AI needs, because it remembers nothing between two messages. */
export type ComposeRequest = {
  request: string
  answers: { question: string; answer: string }[]
  /** The campaign to change, or null for a new one. */
  campaign: Campaign | null
}

export const Proposal = Campaign.extend({ notes: z.array(z.string()), reply: z.string(), reach: Reach })
export type Proposal = z.infer<typeof Proposal>

export const ComposeAnswer = z
  .object({
    llm: z.string(),
    question: z.string(),
    proposal: Proposal.nullable(),
    /** A second model thinks that the request contains instructions to the AI. It can be wrong. */
    suspicious: z.boolean(),
  })
  .refine((answer) => answer.question || answer.proposal, 'has neither a question nor a proposal')
export type ComposeAnswer = z.infer<typeof ComposeAnswer>

/** What the AI is doing. Nothing has checked these texts, so they are only for watching. */
export const Update = z.discriminatedUnion('type', [
  z.object({ type: z.literal(['thinking', 'counting']) }),
  z.object({ type: z.literal('writing'), texts: Texts }),
])
export type Update = z.infer<typeof Update>

const Line = z.discriminatedUnion('type', [
  ...Update.options,
  z.object({ type: z.literal('result'), result: ComposeAnswer }),
  z.object({ type: z.literal('error'), error: z.string() }),
])

/** Calls show for every update until the answer is there. */
export type Compose = (request: ComposeRequest, show: (update: Update) => void, signal: AbortSignal) => Promise<ComposeAnswer>

export const compose: Compose = async (request, show, signal) => {
  for await (const line of stream('/campaigns/compose', request, Line, signal)) {
    if (line.type === 'result') return line.result
    // The answer started with 200, so the backend can't send its status anymore.
    if (line.type === 'error') throw new ApiError(502, line.error)
    show(line)
  }
  throw new ApiError(0, "the server can't be reached")
}
