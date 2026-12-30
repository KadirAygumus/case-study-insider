import { onScopeDispose, ref } from 'vue'

import { loadProgress, type Progress } from './api'

const everyMs = 1000
/** Asks less often while the server can't be reached. */
const afterErrorMs = 5000

/** How far the sending of one campaign is. Asks again until everything is finished. */
export function useProgress(load: (id: number) => Promise<Progress> = loadProgress) {
  const progress = ref<Progress | null>(null)
  /** The numbers may be old, because the last question got no answer. */
  const lost = ref(false)

  let timer: ReturnType<typeof setTimeout> | undefined
  // Goes up with every campaign, so that an old answer is ignored.
  let latest = 0

  function follow(id: number) {
    stop()
    void ask(id, latest)
  }

  function stop() {
    latest++
    clearTimeout(timer)
    progress.value = null
    lost.value = false
  }

  async function ask(id: number, mine: number) {
    const answer = await load(id).catch(() => null)
    if (mine !== latest) return
    lost.value = answer === null
    if (answer) progress.value = answer
    if (!answer?.finished) timer = setTimeout(() => void ask(id, mine), answer ? everyMs : afterErrorMs)
  }

  // When the page is closed. The tests use it outside of a component.
  onScopeDispose(stop, true)

  return { progress, lost, follow, stop }
}
