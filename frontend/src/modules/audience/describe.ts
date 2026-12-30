import type { Condition } from '@/api/types'

const eitherOne = new Intl.ListFormat('en', { type: 'disjunction', style: 'long' })

/** Puts one condition of the segment rule into words. */
export function describeCondition({ field, op, values, days }: Condition): string {
  if (field === 'city') return `City is ${eitherOne.format(values).replace(', or ', ' or ')}`

  const period = days === 1 ? 'in the last day' : `in the last ${days} days`
  const happened = op === 'within_days'
  if (field === 'cart_add') return `${happened ? 'Added to cart' : 'Nothing added to cart'} ${period}`
  return `${happened ? 'Purchased' : 'No purchase'} ${period}`
}
