import type { Channels } from '@/api/types'

const nameVariable = '{{first_name}}'

/** The same limits as in the backend, which refuses longer texts. */
export const maxLength = { sms: 160, emailSubject: 80 }

export const channelNames: Record<Channels, string> = {
  both: 'SMS and email',
  sms_only: 'Only SMS',
  email_only: 'Only email',
  sms_first: 'SMS first, email if not allowed',
  email_first: 'Email first, SMS if not allowed',
}

/** Cuts a text into pieces, so that the variable can look different from the rest. */
export function splitAtVariable(text: string): { text: string; isName: boolean }[] {
  return text
    .split(/(\{\{first_name\}\})/)
    .filter((piece) => piece !== '')
    .map((piece) => ({ text: piece, isName: piece === nameVariable }))
}

/** Like the backend, counts an emoji as one. "length" would count two. */
export function countCharacters(text: string): number {
  return [...text].length
}
