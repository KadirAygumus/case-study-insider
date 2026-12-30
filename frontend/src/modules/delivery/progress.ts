import { onScopeDispose, ref, shallowRef } from 'vue'

/** Asks less often while the server can't be reached. */
const afterErrorMs = 5000

/** How far the sending is, of one campaign or of all. Asks again until everything is finished. */
export function useProgress<Key extends unknown[], Answer extends { finished: boolean }>(load: (...key: Key) => Promise<Answer>, everyMs = 1000) {
  const progress = shallowRef<Answer | null>(null)
  /** The numbers may be old, because the last question got no answer. */
  const lost = ref(false)

  let timer: ReturnType<typeof setTimeout> | undefined
  // Goes up with every campaign, so that an old answer is ignored.
  let latest = 0

  function follow(...key: Key) {
    stop()
    void ask(key, latest)
  }

  function stop() {
    latest++
    clearTimeout(timer)
    progress.value = null
    lost.value = false
  }

  async function ask(key: Key, mine: number) {
    const answer = await load(...key).catch(() => null)
    if (mine !== latest) return
    lost.value = answer === null
    if (answer) progress.value = answer
    if (!answer?.finished) timer = setTimeout(() => void ask(key, mine), answer ? everyMs : afterErrorMs)
  }

  // When the page is closed. The tests use it outside of a component.
  onScopeDispose(stop, true)

  return { progress, lost, follow, stop }
}
