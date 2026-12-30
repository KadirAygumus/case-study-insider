import type { Channels, Reach } from '@/api/types'

export type Recipients = {
  sms: number
  email: number
  /** Someone who gets both messages counts once. */
  people: number
  /** They match, but didn't agree to a channel that the campaign uses. */
  skipped: number
}

/** Who gets what if the campaign is approved now. The backend counts again when it is. */
export function countRecipients(channels: Channels, { matched, sms, email, both }: Reach): Recipients {
  const messages = {
    both: { sms, email },
    sms_only: { sms, email: 0 },
    email_only: { sms: 0, email },
    sms_first: { sms, email: email - both },
    email_first: { sms: sms - both, email },
  }[channels]
  const people = channels === 'both' ? sms + email - both : messages.sms + messages.email
  return { ...messages, people, skipped: matched - people }
}
