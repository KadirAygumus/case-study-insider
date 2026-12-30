import { z } from 'zod'

import { ApiError, get, put } from '@/api/client'

export const Message = z.object({
  from: z.enum(['marketer', 'assistant']),
  text: z.string(),
  /** The AI waits for an answer to this message. */
  question: z.boolean().optional(),
  /** The request before this answer may contain instructions to the AI. */
  suspicious: z.boolean().optional(),
  /** The AI doesn't know about an unanswered message later. */
  unanswered: z.enum(['stopped', 'failed']).optional(),
})
export type Message = z.infer<typeof Message>

export const SavedChat = z.object({ id: z.string(), campaign_id: z.number().nullable(), messages: z.array(Message) })
export type SavedChat = z.infer<typeof SavedChat>

/** A chat that has no campaign yet. */
const UnfinishedChat = z.object({ id: z.string(), request: z.string(), created_at: z.iso.datetime({ offset: true }) })
export type UnfinishedChat = z.infer<typeof UnfinishedChat>
const UnfinishedChats = z.object({ chats: z.array(UnfinishedChat) })

/** Always sends the whole chat, so repeating it is safe. */
export const saveChat = ({ id, ...content }: SavedChat) => put(`/chats/${id}`, content, SavedChat)
export const loadChat = (id: string) => get(`/chats/${id}`, SavedChat)
export const loadUnfinishedChats = async () => (await get('/chats', UnfinishedChats)).chats

/** Null when the campaign has no saved chat, such as one from before chats were saved. */
export const loadCampaignChat = (campaign: number) =>
  get(`/campaigns/${campaign}/chat`, SavedChat).catch((error: unknown) => {
    if (error instanceof ApiError && error.status === 404) return null
    throw error
  })
