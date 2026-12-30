import { Events } from '@wailsio/runtime'
import { App } from '../../../bindings/github.com/ernilambar/chatmio'
import { Config } from '../../../bindings/github.com/ernilambar/chatmio/pkg/config'
import {
  Attachment,
  AttachmentInput,
  Message,
  Thread,
  ThreadSettings,
  ToolStep
} from '../../../bindings/github.com/ernilambar/chatmio/pkg/db'

interface ChatDelta {
  threadId: string
  delta: string
  reasoning: string
}

interface ChatTool {
  threadId: string
  index: number
  step: ToolStep
  running: boolean
}

export interface StreamTool {
  step: ToolStep
  running: boolean
}

interface ChatDone {
  threadId: string
  message: Message
}

interface ChatTitle {
  threadId: string
  title: string
}

const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024
const MAX_TOTAL_ATTACHMENT_BYTES = 20 * 1024 * 1024
const MAX_ATTACHMENTS = 10

async function readAttachment(file: File): Promise<AttachmentInput> {
  // WKWebView on the oldest supported macOS lacks Promise.withResolvers.
  const dataUrl = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(reader.error ?? new Error(`Could not read ${file.name}`))
    reader.readAsDataURL(file)
  })
  const comma = dataUrl.indexOf(',')
  if (comma < 0) throw new Error(`Could not read ${file.name}`)
  return AttachmentInput.createFrom({
    name: file.name,
    mimeType: file.type || 'application/octet-stream',
    data: dataUrl.slice(comma + 1)
  })
}

async function readAttachments(files: File[]): Promise<AttachmentInput[]> {
  if (files.length === 0) return []
  if (files.length > MAX_ATTACHMENTS) {
    throw new Error(`Attach at most ${MAX_ATTACHMENTS} files.`)
  }
  let total = 0
  for (const file of files) {
    if (file.size === 0) {
      throw new Error(`${file.name} is empty.`)
    }
    if (file.size > MAX_ATTACHMENT_BYTES) {
      throw new Error(`${file.name} is larger than 10 MB.`)
    }
    total += file.size
  }
  if (total > MAX_TOTAL_ATTACHMENT_BYTES) {
    throw new Error('Attachments exceed 20 MB total.')
  }
  return Promise.all(files.map(readAttachment))
}

class ChatStore {
  config = $state<Config | null>(null)
  threads = $state<Thread[]>([])
  messages = $state<Message[]>([])
  models = $state<string[]>([])
  activeId = $state<string | null>(null)
  tempThread = $state<Thread | null>(null)
  streaming = $state(false)
  streamText = $state('')
  streamReasoning = $state('')
  streamTools = $state<StreamTool[]>([])
  error = $state<string | null>(null)

  private unsubscribers: Array<() => void> = []
  private failedSend = $state<{ content: string; files: File[] } | null>(null)
  // creating serializes thread creation so a double click cannot insert two
  // blank chats before the first one is active.
  private creating = false
  // generation increments on every chat switch so a slower earlier load
  // cannot overwrite the chat that is now active.
  private generation = 0
  // cancelRequested records Stop pressed before the request was sent.
  private cancelRequested = false

  get activeThread(): Thread | null {
    if (this.tempThread?.id === this.activeId) return this.tempThread
    return this.threads.find((thread) => thread.id === this.activeId) ?? null
  }

  // temporary is true while the active chat is not written to disk.
  get temporary(): boolean {
    return this.tempThread !== null && this.tempThread.id === this.activeId
  }

  // newChatOpen is true while the active chat is an untouched persisted chat;
  // creating another one would only add a blank thread.
  get newChatOpen(): boolean {
    return !this.temporary && this.activeThread !== null && this.messages.length === 0
  }

  // newTemporaryOpen is true while the active chat is an untouched temporary
  // chat, which a second temporary chat would replace with no benefit.
  get newTemporaryOpen(): boolean {
    return this.temporary && this.messages.length === 0
  }

  get canRetry(): boolean {
    if (this.streaming) return false
    const last = this.messages[this.messages.length - 1]
    return last?.role === 'user' || this.failedSend !== null
  }

  get activeModel(): string {
    return this.activeThread?.model || this.config?.chatModel || ''
  }

  // contextWindow is the chat's own window, else the global default; 0 means
  // no warning.
  get contextWindow(): number {
    return this.activeThread?.contextWindow || this.config?.contextWindow || 0
  }

  // contextUsed is the token count of the latest reply's full exchange, which
  // approximates how much of the window the chat occupies.
  get contextUsed(): number {
    for (let i = this.messages.length - 1; i >= 0; i--) {
      const message = this.messages[i]
      if (message.role === 'assistant' && message.promptTokens > 0) {
        return message.promptTokens + message.completionTokens
      }
    }
    return 0
  }

  async init(): Promise<void> {
    this.config = await App.GetConfig()
    this.listen()
    try {
      this.threads = await App.ListThreads()
    } catch (err) {
      // The chat database is unavailable; temporary chats still work.
      this.error = err instanceof Error ? err.message : String(err)
      void this.loadModels()
      return
    }
    // Open on a fresh chat; reuse the latest thread if it is still empty so
    // launches don't accumulate blank threads.
    const first = this.threads[0]
    if (first && (await App.GetMessages(first.id)).length === 0) {
      await this.select(first.id)
    } else if (this.chatModelReady) {
      await this.createThread()
    }
    // Drop other blank threads left behind by duplicate "New chat" presses.
    // The backend checks and deletes in one statement, so a chat that gets a
    // message meanwhile survives.
    try {
      await App.DeleteEmptyThreads(this.activeId ?? '')
      this.threads = await App.ListThreads()
    } catch {
      // Cleanup is best-effort.
    }
    void this.loadModels()
  }

  private resetStream(): void {
    this.streamText = ''
    this.streamReasoning = ''
    this.streamTools = []
  }

  destroy(): void {
    for (const unsubscribe of this.unsubscribers) unsubscribe()
    this.unsubscribers = []
  }

  private listen(): void {
    this.unsubscribers.push(
      Events.On('chat:delta', (event) => {
        const payload = event.data as ChatDelta
        if (payload.threadId !== this.activeId) return
        this.streamText += payload.delta
        this.streamReasoning += payload.reasoning
      }),
      Events.On('chat:tool', (event) => {
        const payload = event.data as ChatTool
        if (payload.threadId !== this.activeId) return
        const next = [...this.streamTools]
        next[payload.index] = { step: payload.step, running: payload.running }
        this.streamTools = next
      }),
      // Show the finished reply at once. The send, regenerate or edit call
      // that started it reloads the thread when it returns, so reloading here
      // too would read every message and attachment twice.
      Events.On('chat:done', (event) => {
        const payload = event.data as ChatDone
        if (payload.threadId !== this.activeId) return
        this.resetStream()
        this.messages = [...this.messages, Message.createFrom(payload.message)]
      }),
      Events.On('chat:title', async (event) => {
        const payload = event.data as ChatTitle
        this.threads = this.threads.map((thread) =>
          thread.id === payload.threadId
            ? Thread.createFrom({ ...thread, title: payload.title })
            : thread
        )
        // A reply refresh may still be in flight with the old title; reconcile
        // once more now that the title is committed.
        this.threads = await App.ListThreads()
      })
    )
  }

  async loadModels(): Promise<void> {
    const cfg = this.config
    if (!cfg || !cfg.baseUrl.trim()) {
      this.models = []
      return
    }
    try {
      this.models = (await App.ListModels(cfg.baseUrl, cfg.apiKey)).models
    } catch {
      this.models = []
    }
  }

  private async dropTemporary(): Promise<void> {
    const temporary = this.tempThread
    if (!temporary) return
    this.tempThread = null
    // Leave nothing of the discarded chat on screen, even if what replaces it
    // fails to load.
    if (this.activeId === temporary.id) {
      this.activeId = null
      this.messages = []
      this.resetStream()
    }
    try {
      await App.DeleteThread(temporary.id)
    } catch {
      // The chat is already gone locally; backend cleanup is best-effort.
    }
  }

  get chatModelReady(): boolean {
    return !!this.config?.chatModel.trim()
  }

  async createThread(): Promise<void> {
    if (this.streaming || !this.chatModelReady || this.creating) return
    // Already on an untouched persisted chat: pressing New chat again is a
    // no-op instead of inserting another blank thread.
    if (this.newChatOpen) return
    this.creating = true
    const generation = ++this.generation
    try {
      await this.dropTemporary()
      const thread = await App.CreateThread()
      this.threads = [thread, ...this.threads]
      if (generation !== this.generation) return
      this.activeId = thread.id
      this.messages = []
      this.error = null
      this.failedSend = null
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    } finally {
      this.creating = false
    }
  }

  // createTemporaryThread starts a chat whose messages are never written to
  // disk. Switching away from it discards it.
  async createTemporaryThread(): Promise<void> {
    if (this.streaming || !this.chatModelReady || this.creating) return
    // Already on an untouched temporary chat: pressing it again is a no-op.
    if (this.newTemporaryOpen) return
    this.creating = true
    const generation = ++this.generation
    try {
      await this.dropTemporary()
      const thread = await App.CreateTemporaryThread()
      if (generation !== this.generation) {
        // Another chat was opened meanwhile; discard this one.
        void App.DeleteThread(thread.id).catch(() => {})
        return
      }
      this.tempThread = thread
      this.activeId = thread.id
      this.messages = []
      this.error = null
      this.failedSend = null
      this.resetStream()
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    } finally {
      this.creating = false
    }
  }

  async select(id: string): Promise<void> {
    if (this.streaming || id === this.activeId) return
    const generation = ++this.generation
    if (this.tempThread && id !== this.tempThread.id) {
      await this.dropTemporary()
      if (generation !== this.generation) return
    }
    this.activeId = id
    this.error = null
    this.resetStream()
    this.failedSend = null
    const messages = await App.GetMessages(id)
    if (generation !== this.generation) return
    this.messages = messages
  }

  // send returns false when nothing was sent (invalid attachments or Stop
  // pressed first), so the composer can restore the draft.
  async send(content: string, files: File[] = []): Promise<boolean> {
    content = content.trim()
    if ((!content && files.length === 0) || this.streaming || !this.activeId) return false

    const threadId = this.activeId
    this.streaming = true
    this.cancelRequested = false
    this.error = null
    this.resetStream()
    this.failedSend = null

    let attachments: AttachmentInput[]
    try {
      attachments = await readAttachments(files)
    } catch (err) {
      this.streaming = false
      this.error = err instanceof Error ? err.message : String(err)
      return false
    }
    if (this.cancelRequested) {
      this.streaming = false
      return false
    }

    const optimisticAttachments = attachments.map((attachment) =>
      Attachment.createFrom({
        id: crypto.randomUUID(),
        messageId: '',
        name: attachment.name,
        mimeType: attachment.mimeType,
        size: Math.floor((attachment.data.length * 3) / 4),
        dataUrl: attachment.mimeType.startsWith('image/')
          ? `data:${attachment.mimeType};base64,${attachment.data}`
          : undefined,
        createdAt: Date.now()
      })
    )

    this.messages = [
      ...this.messages,
      Message.createFrom({
        id: crypto.randomUUID(),
        threadId,
        role: 'user',
        content,
        attachments: optimisticAttachments,
        createdAt: Date.now()
      })
    ]

    try {
      await App.SendMessage(threadId, content, attachments)
      this.failedSend = null
      this.messages = await App.GetMessages(threadId)
      this.threads = await App.ListThreads()
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
      this.failedSend = { content, files }
      this.resetStream()
      this.messages = await App.GetMessages(threadId)
    } finally {
      this.streaming = false
    }
    return true
  }

  // cancel stops the in-flight reply. The partial reply is kept by the backend.
  // Pressed while attachments are still being read, it stops the send itself.
  async cancel(): Promise<void> {
    if (!this.streaming) return
    this.cancelRequested = true
    try {
      await App.CancelReply()
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    }
  }

  // retry re-runs the failed turn. When the user message was already stored,
  // only the assistant reply is missing, so regenerate covers it; otherwise the
  // original prompt and attachments are sent again.
  async retry(): Promise<void> {
    if (this.streaming || !this.activeId) return
    const last = this.messages[this.messages.length - 1]
    if (last?.role === 'user') {
      await this.regenerate()
      return
    }
    const failed = this.failedSend
    if (!failed) return
    this.failedSend = null
    await this.send(failed.content, failed.files)
  }

  // regenerate drops the trailing assistant reply and asks for a new one.
  async regenerate(): Promise<void> {
    if (this.streaming || !this.activeId) return

    const threadId = this.activeId
    this.streaming = true
    this.error = null
    this.resetStream()

    const messages = [...this.messages]
    while (messages.length > 0 && messages[messages.length - 1].role === 'assistant') {
      messages.pop()
    }
    this.messages = messages

    try {
      await App.RegenerateReply(threadId)
      this.failedSend = null
      this.messages = await App.GetMessages(threadId)
      this.threads = await App.ListThreads()
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
      this.resetStream()
      this.messages = await App.GetMessages(threadId)
    } finally {
      this.streaming = false
    }
  }

  // edit replaces a user message, discards everything that followed it and
  // streams a fresh reply. Attachments are kept by the backend.
  async edit(messageId: string, content: string): Promise<void> {
    content = content.trim()
    if (!content || this.streaming || !this.activeId) return

    const threadId = this.activeId
    this.streaming = true
    this.error = null
    this.resetStream()

    const index = this.messages.findIndex((message) => message.id === messageId)
    if (index >= 0) {
      const next = this.messages.slice(0, index + 1)
      next[index] = Message.createFrom({ ...next[index], content })
      this.messages = next
    }

    try {
      await App.EditMessage(threadId, messageId, content)
      this.failedSend = null
      this.messages = await App.GetMessages(threadId)
      this.threads = await App.ListThreads()
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
      this.resetStream()
      this.messages = await App.GetMessages(threadId)
    } finally {
      this.streaming = false
    }
  }

  private updateThread(threadId: string, patch: Partial<Thread>): void {
    if (this.tempThread?.id === threadId) {
      this.tempThread = Thread.createFrom({ ...this.tempThread, ...patch })
      return
    }
    this.threads = this.threads.map((thread) =>
      thread.id === threadId ? Thread.createFrom({ ...thread, ...patch }) : thread
    )
  }

  async saveConfig(next: Config): Promise<void> {
    await App.SaveConfig(next)
    this.config = await App.GetConfig()
    void this.loadModels()
  }

  async setThreadModel(model: string): Promise<void> {
    if (!this.activeId || this.streaming) return
    const threadId = this.activeId
    try {
      await App.SetThreadModel(threadId, model)
      this.updateThread(threadId, { model })
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    }
  }

  async setThreadWebTools(enabled: boolean): Promise<void> {
    if (!this.activeId) return
    const threadId = this.activeId
    try {
      await App.SetThreadWebTools(threadId, enabled)
      this.updateThread(threadId, { webTools: enabled })
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    }
  }

  async setThreadSettings(settings: ThreadSettings): Promise<void> {
    if (!this.activeId) return
    const threadId = this.activeId
    await App.SetThreadSettings(threadId, settings)
    this.updateThread(threadId, { ...settings })
  }

  async renameThread(threadId: string, title: string): Promise<void> {
    title = title.trim()
    if (!title) return
    try {
      await App.RenameThread(threadId, title)
      this.updateThread(threadId, { title })
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    }
  }

  async deleteThread(threadId: string): Promise<void> {
    if (this.streaming) return
    try {
      await App.DeleteThread(threadId)
      if (this.tempThread?.id === threadId) this.tempThread = null
      const wasActive = this.activeId === threadId
      this.threads = this.threads.filter((thread) => thread.id !== threadId)
      if (!wasActive) return

      this.activeId = null
      this.messages = []
      this.resetStream()
      const next = this.threads[0]
      if (next) {
        await this.select(next.id)
      } else {
        await this.createThread()
      }
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err)
    }
  }
}

export const chat = new ChatStore()
