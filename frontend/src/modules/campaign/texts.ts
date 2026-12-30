import type { Campaign, Channels } from '@/api/types'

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

export type Mistakes = Partial<Record<'sms' | 'email_subject' | 'email_body', string>>

export const usesSMS = ({ channels }: Campaign) => channels !== 'email_only'
export const usesEmail = ({ channels }: Campaign) => channels !== 'sms_only'

/** The backend refuses a text for a channel that isn't used. */
export function onlyUsedTexts(campaign: Campaign): Campaign {
  return {
    ...campaign,
    ...(!usesSMS(campaign) && { sms: '' }),
    ...(!usesEmail(campaign) && { email_subject: '', email_body: '' }),
  }
}

/** Finds what the marketer should see while typing. The backend checks everything else. */
export function findMistakes(campaign: Campaign): Mistakes {
  const mistakes: Mistakes = {}
  if (usesSMS(campaign)) {
    if (!campaign.sms.trim()) mistakes.sms = 'The SMS has no text.'
    if (countCharacters(campaign.sms) > maxLength.sms) mistakes.sms = `The SMS is longer than ${maxLength.sms} characters.`
  }
  if (usesEmail(campaign)) {
    if (!campaign.email_subject.trim()) mistakes.email_subject = 'The email has no subject.'
    if (countCharacters(campaign.email_subject) > maxLength.emailSubject) {
      mistakes.email_subject = `The email subject is longer than ${maxLength.emailSubject} characters.`
    }
    if (!campaign.email_body.trim()) mistakes.email_body = 'The email has no text.'
  }
  return mistakes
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
