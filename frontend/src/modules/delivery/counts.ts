import type { ChannelOverview, ChannelProgress } from './api'

type Counts = ChannelOverview['messages']

/** How many messages have a result, whether it is good or bad. */
export function countResults({ queued, sending, sent, failed, skipped }: Counts) {
  const done = sent + failed + skipped
  const total = done + queued + sending
  // Rounded down, so that 100% means that nothing is left.
  return { done, total, percent: total > 0 ? Math.floor((done / total) * 100) : 0 }
}

export function addUp(channels: ChannelProgress[]): Counts {
  const sum = (status: keyof Counts) => channels.reduce((total, { messages }) => total + messages[status], 0)
  return { queued: sum('queued'), sending: sum('sending'), sent: sum('sent'), failed: sum('failed'), skipped: sum('skipped') }
}

/** The backend also names a channel that this campaign doesn't use. */
export const usedChannels = (channels: ChannelProgress[]) => channels.filter(({ messages }) => countResults(messages).total > 0)

export const channelName = ({ channel }: Pick<ChannelOverview, 'channel'>) => (channel === 'sms' ? 'SMS' : 'Email')

export const formatCount = (count: number) => count.toLocaleString('en-US')
