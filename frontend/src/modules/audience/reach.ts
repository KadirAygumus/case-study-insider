import { ref } from 'vue'

import { post } from '@/api/client'
import { Reach, type Rule } from '@/api/types'

export const countReach = (rule: Rule) => post('/segments/preview', rule, Reach)

/** How many people the campaign on the screen can reach. Null while nobody has counted them. */
export function useReach(countPeople: (rule: Rule) => Promise<Reach> = countReach) {
  const reach = ref<Reach | null>(null)
  const failed = ref(false)
  let latest = 0

  /** For numbers that came with the campaign. Null forgets the old ones. */
  function show(known: Reach | null) {
    latest++
    reach.value = known
    failed.value = false
  }

  async function count(rule: Rule) {
    show(null)
    const mine = latest
    const counted = await countPeople(rule).catch(() => null)
    // Newer numbers may have arrived in the meantime.
    if (mine !== latest) return
    reach.value = counted
    failed.value = counted === null
  }

  return { reach, failed, show, count }
}
