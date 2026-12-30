import { ref } from 'vue'

import { ApiError } from '@/api/client'
import type { Campaign } from '@/api/types'

import { compose as composeWithApi, type Compose, type ComposeRequest, type Proposal } from './api'

export type Message = { from: 'marketer' | 'assistant'; text: string }
export type Problem = { message: string; canRetry: boolean }

/** The chat between the marketer and the AI, and the campaign it leads to. */
export function useConversation(compose: Compose = composeWithApi) {
  const messages = ref<Message[]>([])
  const proposal = ref<Proposal | null>(null)
  const llm = ref('')
  const busy = ref(false)
  const problem = ref<Problem | null>(null)

  // The question that waits for an answer, with the request it is about.
  let open: { request: ComposeRequest; question: string } | null = null
  let failed: ComposeRequest | null = null

  /** Sends an answer, a change to the campaign on the screen, or a first request. */
  async function send(text: string) {
    text = text.trim()
    if (!text || busy.value) return

    messages.value.push({ from: 'marketer', text })
    if (open) {
      const { request, question } = open
      await ask({ ...request, answers: [...request.answers, { question, answer: text }] })
    } else {
      await ask({ request: text, answers: [], campaign: proposal.value && toCampaign(proposal.value) })
    }
  }

  async function retry() {
    if (failed && problem.value?.canRetry && !busy.value) await ask(failed)
  }

  function startOver() {
    if (busy.value) return
    messages.value = []
    proposal.value = null
    problem.value = null
    open = null
    failed = null
  }

  async function ask(request: ComposeRequest) {
    busy.value = true
    problem.value = null
    try {
      const answer = await compose(request)
      llm.value = answer.llm
      if (answer.proposal) {
        open = null
        proposal.value = answer.proposal
        messages.value.push({ from: 'assistant', text: summarize(answer.proposal, request.campaign !== null) })
      } else {
        open = { request, question: answer.question }
        messages.value.push({ from: 'assistant', text: answer.question })
      }
    } catch (error) {
      failed = request
      problem.value = {
        message: error instanceof ApiError ? error.message : 'something went wrong',
        // Sending the same thing again can't help when the backend refused it.
        canRetry: !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      }
    } finally {
      busy.value = false
    }
  }

  return { messages, proposal, llm, busy, problem, send, retry, startOver }
}

/** Leaves out what the backend doesn't accept back: the notes and the numbers. */
function toCampaign({ rule, channels, sms, email_subject, email_body }: Proposal): Campaign {
  return { rule, channels, sms, email_subject, email_body }
}

function summarize({ reach: { matched } }: Proposal, changed: boolean): string {
  const ready = changed ? 'Your campaign is updated' : 'Your campaign is ready'
  if (matched === 0) return `${ready}, but nobody matches.`
  return `${ready}. ${matched === 1 ? '1 person matches' : `${matched.toLocaleString('en-US')} people match`}.`
}
