import { computed, ref } from 'vue'

import { ApiError } from '@/api/client'
import type { Campaign } from '@/api/types'

import { compose as composeWithApi, type Compose, type ComposeRequest, type Proposal, type Update } from './api'
import type { Message } from './chats'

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
  /** What the AI is doing, or null when it does nothing. */
  const update = ref<Update | null>(null)
  const busy = computed(() => update.value !== null)
  const problem = ref<Problem | null>(null)

  let failed: Words | null = null
  let running: AbortController | null = null

  /**
   * Sends an answer, a change to the campaign on the screen, or a first request. It takes
   * the place of a message that is still running.
   */
  async function send(text: string) {
    text = text.trim()
    if (!text) return

    stop()
    // The marketer didn't try again, so the last message stays without an answer.
    if (problem.value) messages.value.at(-1)!.unanswered = 'failed'
    const open = openQuestion(messages.value)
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

  function stop() {
    if (!running) return
    running.abort()
    running = null
    update.value = null
    // The answer would come after it, so this is still the last one.
    messages.value.at(-1)!.unanswered = 'stopped'
  }

  function startOver() {
    if (busy.value) return
    messages.value = []
    problem.value = null
    failed = null
  }

  /** Goes on with a saved chat. */
  function load(saved: Message[]) {
    messages.value = [...saved]
    const last = messages.value.at(-1)
    // The page was closed before the AI answered.
    if (last?.from === 'marketer') last.unanswered ??= 'failed'
  }

  async function ask(words: Words) {
    const mine = new AbortController()
    running = mine
    update.value = { type: 'thinking' }
    problem.value = null
    const campaign = screen.campaign()
    try {
      const answer = await compose({ ...words, campaign }, (next) => running === mine && (update.value = next), mine.signal)
      if (running !== mine) return
      llm.value = answer.llm
      const warning = answer.suspicious ? { suspicious: true } : {}
      if (answer.proposal) {
        screen.onProposal(answer.proposal)
        messages.value.push({ from: 'assistant', text: answer.proposal.reply.trim() || summarize(answer.proposal, campaign !== null), ...warning })
      } else {
        messages.value.push({ from: 'assistant', text: answer.question, question: true, ...warning })
      }
    } catch (error) {
      if (running !== mine) return
      failed = words
      problem.value = {
        message: error instanceof ApiError ? error.message : 'something went wrong',
        // Sending the same thing again can't help when the backend refused it.
        canRetry: !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      }
    } finally {
      if (running === mine) {
        running = null
        update.value = null
      }
    }
  }

  return { messages, llm, update, busy, problem, send, stop, retry, startOver, load }
}

/** The question that waits for an answer, with what was said before it. */
function openQuestion(messages: Message[]): { words: Words; question: string } | null {
  const answered = messages.filter((message) => !message.unanswered)
  const question = answered.pop()
  let words = answered.pop()
  if (!question?.question || !words) return null

  const answers: Words['answers'] = []
  while (answered.at(-1)?.question && answered.length > 1) {
    answers.unshift({ question: answered.pop()!.text, answer: words.text })
    words = answered.pop()!
  }
  return { words: { request: words.text, answers }, question: question.text }
}

/** Only for when the AI wrote no reply. */
function summarize({ reach: { matched } }: Proposal, changed: boolean): string {
  const ready = changed ? 'Your campaign is updated' : 'Your campaign is ready'
  if (matched === 0) return `${ready}, but nobody matches.`
  return `${ready}. ${matched === 1 ? '1 person matches' : `${matched.toLocaleString('en-US')} people match`}.`
}
