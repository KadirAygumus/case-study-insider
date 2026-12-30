import { z } from 'zod'

import { get } from '@/api/client'

const ChannelOverview = z.object({
  channel: z.enum(['sms', 'email']),
  /** The provider asked to wait a moment. */
  paused: z.boolean(),
  /** The provider can't be reached. */
  stopped: z.boolean(),
  messages: z.object({
    queued: z.number(),
    sending: z.number(),
    sent: z.number(),
    failed: z.number(),
    skipped: z.number(),
  }),
})
export type ChannelOverview = z.infer<typeof ChannelOverview>

/** All campaigns together. */
export const Overview = z.object({
  /** No message waits anymore. */
  finished: z.boolean(),
  channels: z.array(ChannelOverview),
})
export type Overview = z.infer<typeof Overview>

const ChannelProgress = ChannelOverview.extend({
  /** Failed or skipped messages that the provider may have sent without telling us. */
  may_have_arrived: z.number(),
  /** Only the most common reasons. */
  problems: z.array(z.object({ status: z.enum(['failed', 'skipped']), reason: z.string(), messages: z.number() })),
})
export type ChannelProgress = z.infer<typeof ChannelProgress>

export const Progress = z.object({
  /** Nothing will change anymore. */
  finished: z.boolean(),
  channels: z.array(ChannelProgress),
})
export type Progress = z.infer<typeof Progress>

export const loadOverview = () => get('/delivery', Overview)
export const loadProgress = (id: number) => get(`/campaigns/${id}/delivery`, Progress)
