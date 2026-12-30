import { expect, test } from 'vitest'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

import AudienceCard from './AudienceCard.vue'

const render = (matched: number) =>
  renderToString(createSSRApp(AudienceCard, { rule: { conditions: [] }, reach: { matched, sms: 0, email: 0, both: 0 }, failed: false }))

test('warns when nobody matches', async () => {
  expect(await render(0)).toContain('Nobody matches')
  expect(await render(1)).not.toContain('Nobody matches')
})
