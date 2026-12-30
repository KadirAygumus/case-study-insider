import { expect, test } from 'vitest'

import { countCharacters, splitAtVariable } from './texts'

test('finds every place for the name', () => {
  expect(splitAtVariable('Merhaba {{first_name}}, selam {{first_name}}')).toEqual([
    { text: 'Merhaba ', isName: false },
    { text: '{{first_name}}', isName: true },
    { text: ', selam ', isName: false },
    { text: '{{first_name}}', isName: true },
  ])
  expect(splitAtVariable('Merhaba')).toEqual([{ text: 'Merhaba', isName: false }])
})

test('counts characters like the backend, so an emoji is one', () => {
  expect(countCharacters('Şık 🎉')).toBe(5)
})
