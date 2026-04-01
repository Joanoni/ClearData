import client from './client'

/**
 * Send a chat message to the AI.
 * @param {Array<{role: string, content: string}>} messages
 * @returns {Promise<{reply: string, table: {columns: string[], rows: object[]} | null}>}
 */
export async function sendChatMessage(messages) {
  const res = await client.post('/ai/chat', { messages })
  return res.data
}
