import { ref } from 'vue'

import { ApiError } from '@/api/client'
import type { Campaign } from '@/api/types'

import { compose as composeWithApi, type Compose, type ComposeRequest, type Proposal } from './api'

export type Message = { from: 'marketer' | 'assistant'; text: string }
export type Problem = { message: string; canRetry: boolean }

/** What the marketer said. The campaign is added when it's sent, so it has their latest edits. */
type Words = Omit<ComposeRequest, 'campaign'>

type Screen = {
  /** The campaign on the screen, or null when there is none yet. */
  campaign: () => Campaign | null
  onProposal: (proposal: Proposal) => void
}

/** The chat between the marketer and the AI. The campaign itself is kept outside of it. */
export function useConversation(screen: Screen, compose: Compose = composeWithApi) {
  const messages = ref<Message[]>([])
  const llm = ref('')
  const busy = ref(false)
  const problem = ref<Problem | null>(null)

  // The question that waits for an answer, with what was said before it.
  let open: { words: Words; question: string } | null = null
  let failed: Words | null = null

  /** Sends an answer, a change to the campaign on the screen, or a first request. */
  async function send(text: string) {
    text = text.trim()
    if (!text || busy.value) return

    messages.value.push({ from: 'marketer', text })
    if (open) {
      const { words, question } = open
      await ask({ ...words, answers: [...words.answers, { question, answer: text }] })
    } else {
      await ask({ request: text, answers: [] })
    }
  }

  async function retry() {
    if (failed && problem.value?.canRetry && !busy.value) await ask(failed)
  }

  function startOver() {
    if (busy.value) return
    messages.value = []
    problem.value = null
    open = null
    failed = null
  }

  async function ask(words: Words) {
    busy.value = true
    problem.value = null
    const campaign = screen.campaign()
    try {
      const answer = await compose({ ...words, campaign })
      llm.value = answer.llm
      if (answer.proposal) {
        open = null
        screen.onProposal(answer.proposal)
        messages.value.push({ from: 'assistant', text: summarize(answer.proposal, campaign !== null) })
      } else {
        open = { words, question: answer.question }
        messages.value.push({ from: 'assistant', text: answer.question })
      }
    } catch (error) {
      failed = words
      problem.value = {
        message: error instanceof ApiError ? error.message : 'something went wrong',
        // Sending the same thing again can't help when the backend refused it.
        canRetry: !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      }
    } finally {
      busy.value = false
    }
  }

  return { messages, llm, busy, problem, send, retry, startOver }
}

function summarize({ reach: { matched } }: Proposal, changed: boolean): string {
  const ready = changed ? 'Your campaign is updated' : 'Your campaign is ready'
  if (matched === 0) return `${ready}, but nobody matches.`
  return `${ready}. ${matched === 1 ? '1 person matches' : `${matched.toLocaleString('en-US')} people match`}.`
}
