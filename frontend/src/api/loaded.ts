import { ref, shallowRef } from 'vue'

/** Something that the page only reads. */
export function useLoaded<Answer>(read: () => Promise<Answer>) {
  /** Null until the first answer. */
  const answer = shallowRef<Answer | null>(null)
  const failed = ref(false)

  async function load() {
    const next = await read().catch(() => null)
    failed.value = next === null
    if (next !== null) answer.value = next
  }

  return { answer, failed, load }
}
