import { computed, onScopeDispose, ref } from 'vue'

import { ApiError } from '@/api/client'
import { newKey } from '@/api/key'

import { saveChat, type SavedChat } from './chats'

const tryAgainMs = 5000

/** Saves the chat on the screen after every message, and opens a saved one. */
export function useHistory(save: (chat: SavedChat) => Promise<unknown> = saveChat) {
  const id = ref(newKey())
  /** Why a chat can't be opened. */
  const problem = ref<{ message: string; canRetry: boolean } | null>(null)
  const saveFailed = ref(false)
  // By id, because the marketer can start over while the old chat is still being saved.
  const waiting = ref(new Map<string, SavedChat>())
  const unsaved = computed(() => waiting.value.size > 0)

  let saved = ''
  let running = false
  let timer: ReturnType<typeof setTimeout> | undefined

  function keep(content: Omit<SavedChat, 'id'>) {
    // A copy, because the messages on the screen go on changing.
    const text = JSON.stringify({ id: id.value, ...content })
    if (text === saved) return
    saved = text
    problem.value = null
    waiting.value.set(id.value, JSON.parse(text))
    void saveWaiting()
  }

  /** One after the other, so that an older chat never replaces a newer one. */
  async function saveWaiting() {
    clearTimeout(timer)
    if (running) return
    running = true
    for (let chat = nextChat(); chat; chat = nextChat()) {
      try {
        await save(chat)
        saveFailed.value = false
        forget(chat)
      } catch (error) {
        saveFailed.value = true
        // Sending the same thing again can't help when the backend refused it.
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) forget(chat)
        else {
          timer = setTimeout(() => void saveWaiting(), tryAgainMs)
          break
        }
      }
    }
    running = false
  }

  const nextChat = (): SavedChat | undefined => waiting.value.values().next().value

  /** Unless there is a newer one by now. */
  function forget(chat: SavedChat) {
    if (waiting.value.get(chat.id) === chat) waiting.value.delete(chat.id)
  }

  /** Returns null when there is no chat to go on with. */
  async function open(read: () => Promise<SavedChat | null>): Promise<SavedChat | null> {
    problem.value = null
    try {
      const chat = await read()
      if (chat) {
        id.value = chat.id
        saved = JSON.stringify({ id: chat.id, campaign_id: chat.campaign_id, messages: chat.messages })
      }
      return chat
    } catch (error) {
      const { message, status } = error instanceof ApiError ? error : { message: 'something went wrong', status: 0 }
      problem.value = { message, canRetry: status !== 404 }
      return null
    }
  }

  function startOver() {
    id.value = newKey()
    problem.value = null
    saveFailed.value = false
  }

  // When the page is closed. The tests use it outside of a component.
  onScopeDispose(() => clearTimeout(timer), true)

  return { id, problem, saveFailed, unsaved, keep, open, startOver }
}
