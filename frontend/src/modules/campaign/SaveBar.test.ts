import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import SaveBar from './SaveBar.vue'

// Not the style name disabled:opacity-50.
const disabled = / disabled[ >=]/
const normal = { mistakes: {}, problem: null, saved: true, unsaved: false, approved: false, busy: false, locked: false }
const canApprove = async (changes: Partial<typeof normal>) => {
  const html = await renderToString(createSSRApp(SaveBar, { ...normal, ...changes }))
  const button = html.match(/<button(?:(?!<button).)*Approve and send.*?<\/button>/s)?.[0]
  return button !== undefined && !disabled.test(button)
}

test('only a saved draft can be approved', async () => {
  expect(await canApprove({})).toBe(true)
  for (const state of [{ saved: false, unsaved: true }, { unsaved: true }, { busy: true }, { locked: true }, { approved: true }]) {
    expect(await canApprove(state)).toBe(false)
  }
})
