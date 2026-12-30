import { z } from 'zod'

// The parts of a campaign, in the form the backend sends and accepts them. Each one is
// a check for the answers of the API, and the TypeScript type comes from that check.

export const Condition = z.object({
  field: z.enum(['city', 'cart_add', 'purchase']),
  op: z.enum(['in', 'within_days', 'not_within_days']),
  values: z.array(z.string()),
  days: z.number(),
})
export type Condition = z.infer<typeof Condition>

export const Rule = z.object({ conditions: z.array(Condition) })
export type Rule = z.infer<typeof Rule>

/** How many people match a rule, and how many of them agreed to each channel. */
export const Reach = z.object({ matched: z.number(), sms: z.number(), email: z.number(), both: z.number() })
export type Reach = z.infer<typeof Reach>

export const Channels = z.enum(['both', 'sms_only', 'email_only', 'sms_first', 'email_first'])
export type Channels = z.infer<typeof Channels>

/** The texts of a channel that isn't used are empty. */
export const Texts = z.object({ sms: z.string(), email_subject: z.string(), email_body: z.string() })
export type Texts = z.infer<typeof Texts>

export const Campaign = z.object({ rule: Rule, channels: Channels, ...Texts.shape })
export type Campaign = z.infer<typeof Campaign>
