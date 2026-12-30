import { z } from 'zod'

import { post } from '@/api/client'
import { Campaign, Reach } from '@/api/types'

/** Everything the backend needs, because it remembers nothing between two messages. */
export type ComposeRequest = {
  request: string
  answers: { question: string; answer: string }[]
  /** The campaign to change, or null for a new one. */
  campaign: Campaign | null
}

export const Proposal = Campaign.extend({ notes: z.array(z.string()), reach: Reach })
export type Proposal = z.infer<typeof Proposal>

export const ComposeAnswer = z
  .object({ llm: z.string(), question: z.string(), proposal: Proposal.nullable() })
  .refine((answer) => answer.question || answer.proposal, 'has neither a question nor a proposal')
export type ComposeAnswer = z.infer<typeof ComposeAnswer>

export type Compose = (request: ComposeRequest) => Promise<ComposeAnswer>

export const compose: Compose = (request) => post('/campaigns/compose', request, ComposeAnswer)
