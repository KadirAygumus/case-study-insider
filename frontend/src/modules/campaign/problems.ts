/** The status is the one of the HTTP answer, or 0 when there was none. */
export type SaveProblem = { during: 'save' | 'load' | 'approve'; message: string; status: number }

/** Someone saved or approved the campaign in another tab. */
export const isOutdated = ({ status }: SaveProblem) => status === 409

/** Tells the marketer what happened to their work, and what they can do. */
export function explain(problem: SaveProblem): string {
  const refused = problem.status >= 400 && problem.status < 500
  if (problem.during === 'approve') {
    if (isOutdated(problem)) return 'Nothing was sent. Open the latest version and check it before you approve it.'
    if (refused) return 'Nothing was sent.'
    return "We don't know if the approval worked. You can safely try again: nobody gets a message twice."
  }
  if (isOutdated(problem)) return 'Nothing was overwritten. Opening the latest version replaces your changes here.'
  if (problem.during === 'save' && !refused) return "We don't know if it was saved. Your changes are still here, and you can safely save again."
  return 'Your changes are still here, but not saved.'
}
