import React, { useState, useRef, useEffect } from 'react'
import { sendChatMessage } from '../api/ai'
import ChatTable from '../components/ChatTable'

export default function AIPage() {
  const [messages, setMessages] = useState([])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const messagesEndRef = useRef(null)

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  async function handleSend() {
    if (!input.trim() || loading) return
    const userMsg = { role: 'user', content: input.trim(), table: null }
    const newMessages = [...messages, userMsg]
    setMessages(newMessages)
    setInput('')
    setLoading(true)
    setError(null)
    try {
      // Build the API payload — only role + content, no table field
      const apiPayload = newMessages.map(m => ({ role: m.role, content: m.content }))
      const res = await sendChatMessage(apiPayload)
      setMessages(prev => [
        ...prev,
        { role: 'assistant', content: res.reply, table: res.table ?? null },
      ])
    } catch (e) {
      setError('Failed to get a response. Please try again.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col h-full max-h-[calc(100vh-4rem)]">
      {/* Page header */}
      <div className="flex-shrink-0 mb-4">
        <h1 className="text-2xl font-bold text-gray-800">AI Assistant</h1>
        <p className="text-sm text-gray-500 mt-1">
          Ask questions about your spreadsheet data in natural language.
        </p>
      </div>

      {/* Message list */}
      <div className="flex-1 overflow-y-auto bg-white rounded-2xl border border-gray-200 shadow-sm flex flex-col">
        {messages.length === 0 && !loading ? (
          <div className="flex-1 flex flex-col items-center justify-center text-center text-gray-400 gap-3 p-8">
            <div className="text-5xl">🤖</div>
            <p className="text-lg font-medium text-gray-600">ClearData Assistant</p>
            <p className="text-sm max-w-sm">
              Ask me anything about your spreadsheet data. I can list records, search across
              sheets, and answer questions about your data.
            </p>
          </div>
        ) : (
          <div className="flex-1 flex flex-col gap-4 p-4">
            {messages.map((msg, idx) =>
              msg.role === 'user' ? (
                <div key={idx} className="flex justify-end">
                  <div className="max-w-[70%] bg-blue-600 text-white rounded-2xl rounded-br-sm px-4 py-3 text-sm">
                    {msg.content}
                  </div>
                </div>
              ) : (
                <div key={idx} className="flex justify-start gap-3">
                  <div className="w-8 h-8 rounded-full bg-purple-600 flex items-center justify-center text-white text-xs font-bold flex-shrink-0">
                    AI
                  </div>
                  <div className="max-w-[80%] flex flex-col gap-3">
                    <div className="bg-white border border-gray-200 rounded-2xl rounded-bl-sm px-4 py-3 text-sm text-gray-800 shadow-sm">
                      {msg.content}
                    </div>
                    {msg.table && <ChatTable table={msg.table} />}
                  </div>
                </div>
              )
            )}

            {/* Loading indicator */}
            {loading && (
              <div className="flex justify-start gap-3">
                <div className="w-8 h-8 rounded-full bg-purple-600 flex items-center justify-center text-white text-xs font-bold flex-shrink-0">
                  AI
                </div>
                <div className="bg-white border border-gray-200 rounded-2xl rounded-bl-sm px-4 py-3 text-sm text-gray-500 shadow-sm">
                  <span className="animate-pulse">Thinking…</span>
                </div>
              </div>
            )}

            <div ref={messagesEndRef} />
          </div>
        )}
      </div>

      {/* Input bar */}
      <div className="flex-shrink-0 border-t border-gray-200 bg-white px-4 py-4 rounded-b-2xl mt-0">
        {error && <p className="text-red-500 text-xs mb-2">{error}</p>}
        <div className="flex gap-3 items-end">
          <textarea
            rows={1}
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={e => {
              if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault()
                handleSend()
              }
            }}
            placeholder="Ask about your data..."
            disabled={loading}
            className="flex-1 resize-none rounded-xl border border-gray-300 px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-purple-400 disabled:bg-gray-50 disabled:text-gray-400"
          />
          <button
            onClick={handleSend}
            disabled={loading || !input.trim()}
            className="px-5 py-3 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 disabled:opacity-40 disabled:cursor-not-allowed transition-colors flex-shrink-0"
          >
            {loading ? '…' : 'Send'}
          </button>
        </div>
      </div>
    </div>
  )
}
