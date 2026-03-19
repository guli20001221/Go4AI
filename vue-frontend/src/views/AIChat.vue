<template>
  <div class="ai-chat-container">
    <aside class="session-list">
      <div class="session-list-header">
        <span>Sessions</span>
        <button class="new-chat-btn" @click="createNewSession">+ New Chat</button>
      </div>
      <ul class="session-list-ul">
        <li
          v-for="session in sessionItems"
          :key="session.id"
          :class="['session-item', { active: currentSessionId === session.id }]"
        >
          <button class="session-select-btn" @click="switchSession(session.id)">
            {{ session.name || `Session ${session.id}` }}
          </button>
          <button class="session-delete-btn" @click.stop="deleteSession(session.id)">×</button>
        </li>
      </ul>
    </aside>

    <section class="chat-section">
      <div class="top-bar">
        <button class="back-btn" @click="$router.push('/menu')">Back</button>
        <button class="sync-btn" @click="syncHistory" :disabled="!currentSessionId || tempSession">Sync Session</button>
        <label for="modelType">Model:</label>
        <select id="modelType" v-model="selectedModel" class="model-select">
          <option v-for="option in modelOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
        <span class="model-tip">{{ currentModelDescription }}</span>
        <template v-if="selectedModel === '3'">
          <label class="upload-btn upload-label" :class="{ disabled: uploading }" for="kbFileInput">
            {{ uploading ? 'Uploading...' : 'Upload KB Doc' }}
          </label>
          <span class="upload-tip">{{ uploadedFileName || 'Accepts .txt / .md' }}</span>
          <input
            id="kbFileInput"
            type="file"
            accept=".txt,.md,text/plain,text/markdown"
            :disabled="uploading"
            class="hidden-file-input"
            @click="resetFileInput"
            @change="handleFileChange"
          />
        </template>
        <label class="stream-toggle" for="streamingMode">
          <input id="streamingMode" type="checkbox" v-model="isStreaming" />
          Stream
        </label>
      </div>

      <div v-if="selectedModel === '3'" class="kb-panel">
        <div class="kb-panel-header">
          <span>Current Knowledge Base</span>
          <button class="kb-refresh-btn" @click="loadKnowledgeBaseFiles" :disabled="uploading">Refresh KB</button>
        </div>
        <ul v-if="knowledgeBaseFiles.length" class="kb-file-list">
          <li v-for="file in knowledgeBaseFiles" :key="file.file_name" class="kb-file-item">
            <div class="kb-file-main">
              <span class="kb-file-name">{{ file.file_name }}</span>
              <span class="kb-file-meta">{{ file.upload_count }} upload(s), {{ file.chunk_count }} chunk(s)</span>
            </div>
            <button class="kb-delete-btn" @click="deleteKnowledgeBaseFile(file.file_name)" :disabled="uploading">Delete</button>
          </li>
        </ul>
        <div v-else class="kb-empty">No uploaded knowledge-base documents yet.</div>
      </div>

      <div class="chat-messages" ref="messagesRef">
        <div
          v-for="(message, index) in currentMessages"
          :key="index"
          :class="['message', message.role === 'user' ? 'user-message' : 'ai-message']"
        >
          <div class="message-header">
            <b>{{ message.role === 'user' ? 'You' : 'AI' }}:</b>
            <span v-if="message.meta && message.meta.status === 'streaming'" class="streaming-indicator">streaming</span>
          </div>
          <div class="message-content" v-html="renderMarkdown(message.content)"></div>
        </div>
      </div>

      <div class="chat-input">
        <textarea
          v-model="inputMessage"
          placeholder="Ask something..."
          @keydown.enter.exact.prevent="sendMessage"
          :disabled="loading"
          ref="messageInput"
          rows="1"
        ></textarea>
        <button type="button" :disabled="!inputMessage.trim() || loading" @click="sendMessage" class="send-btn">
          {{ loading ? 'Sending...' : 'Send' }}
        </button>
      </div>
    </section>
  </div>
</template>

<script>
import { ref, nextTick, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../utils/api'

export default {
  name: 'AIChat',
  setup() {
    const sessions = ref({})
    const currentSessionId = ref(null)
    const tempSession = ref(false)
    const currentMessages = ref([])
    const inputMessage = ref('')
    const loading = ref(false)
    const uploading = ref(false)
    const knowledgeBaseFiles = ref([])
    const messagesRef = ref(null)
    const messageInput = ref(null)
    const uploadedFileName = ref('')
    const selectedModel = ref('1')
    const isStreaming = ref(false)

    const modelOptions = [
      { value: '1', label: 'Doubao Chat', description: 'Direct chat with the configured Doubao model' },
      { value: '3', label: 'RAG KB QA', description: 'Answer questions using uploaded knowledge-base documents' }
    ]

    const currentModelDescription = computed(() => {
      const current = modelOptions.find(option => option.value === selectedModel.value)
      return current ? current.description : ''
    })

    const sessionItems = computed(() => Object.values(sessions.value))

    const renderMarkdown = (text) => {
      if (!text && text !== '') return ''
      return String(text)
        .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
        .replace(/\*(.*?)\*/g, '<em>$1</em>')
        .replace(/`(.*?)`/g, '<code>$1</code>')
        .replace(/\n/g, '<br>')
    }

    const resetFileInput = (event) => {
      if (event?.target) {
        event.target.value = ''
      }
    }

    const handleFileChange = async (event) => {
      const [file] = event.target.files || []
      if (!file) return

      const lowerName = file.name.toLowerCase()
      if (!lowerName.endsWith('.txt') && !lowerName.endsWith('.md')) {
        ElMessage.error('Only .txt or .md files are supported')
        return
      }

      const formData = new FormData()
      formData.append('file', file)

      try {
        uploading.value = true
        const response = await api.post('/AI/file/upload', formData, {
          headers: { 'Content-Type': 'multipart/form-data' }
        })
        if (response.data && response.data.status_code === 1000) {
          uploadedFileName.value = file.name
          await loadKnowledgeBaseFiles()
          ElMessage.success('Knowledge-base document uploaded')
        } else {
          ElMessage.error(response.data?.status_msg || 'Knowledge-base upload failed')
        }
      } catch (error) {
        console.error('Upload rag file error:', error)
        ElMessage.error('Knowledge-base upload failed, please retry')
      } finally {
        uploading.value = false
      }
    }

    const loadSessions = async () => {
      try {
        const response = await api.get('/AI/chat/sessions')
        if (response.data && response.data.status_code === 1000 && Array.isArray(response.data.sessions)) {
          const sessionMap = {}
          response.data.sessions.forEach((s) => {
            const sid = String(s.sessionId)
            sessionMap[sid] = {
              id: sid,
              name: s.name || `Session ${sid}`,
              messages: []
            }
          })
          sessions.value = sessionMap
          if (Object.keys(sessionMap).length === 0 && !hasActiveSession()) {
            createNewSession()
          }
        }
      } catch (error) {
        console.error('Load sessions error:', error)
        if (!hasActiveSession()) {
          createNewSession()
        }
      }
    }

    const loadKnowledgeBaseFiles = async () => {
      try {
        const response = await api.get('/AI/file/list')
        if (response.data && response.data.status_code === 1000 && Array.isArray(response.data.files)) {
          knowledgeBaseFiles.value = response.data.files
        } else {
          knowledgeBaseFiles.value = []
        }
      } catch (error) {
        console.error('Load knowledge-base files error:', error)
        knowledgeBaseFiles.value = []
      }
    }

    const deleteKnowledgeBaseFile = async (fileName) => {
      if (!window.confirm(`Delete knowledge-base file "${fileName}"?`)) {
        return
      }

      try {
        const response = await api.post('/AI/file/delete', { fileName })
        if (response.data && response.data.status_code === 1000) {
          if (uploadedFileName.value === fileName) {
            uploadedFileName.value = ''
          }
          await loadKnowledgeBaseFiles()
          ElMessage.success('Knowledge-base file deleted')
        } else {
          ElMessage.error(response.data?.status_msg || 'Failed to delete knowledge-base file')
        }
      } catch (error) {
        console.error('Delete knowledge-base file error:', error)
        ElMessage.error('Failed to delete knowledge-base file')
      }
    }

    const selectNextSessionIDAfterDeletion = (sessionId) => {
      const ids = sessionItems.value.map(session => session.id)
      const index = ids.indexOf(sessionId)
      if (index === -1 || ids.length <= 1) {
        return ''
      }
      if (index > 0) {
        return ids[index - 1]
      }
      return ids[index + 1] || ''
    }

    const deleteSession = async (sessionId) => {
      if (!window.confirm('Delete this session?')) {
        return
      }

      const nextSessionId = selectNextSessionIDAfterDeletion(sessionId)
      try {
        const response = await api.post('/AI/chat/delete', { sessionId })
        if (response.data && response.data.status_code === 1000) {
          delete sessions.value[sessionId]
          if (currentSessionId.value === sessionId) {
            if (nextSessionId) {
              await switchSession(nextSessionId)
            } else {
              createNewSession()
            }
          }
          ElMessage.success('Session deleted')
        } else {
          ElMessage.error(response.data?.status_msg || 'Failed to delete session')
        }
      } catch (error) {
        console.error('Delete session error:', error)
        ElMessage.error('Failed to delete session')
      }
    }

    const createNewSession = () => {
      currentSessionId.value = 'temp'
      tempSession.value = true
      currentMessages.value = []
      nextTick(() => {
        if (messageInput.value) messageInput.value.focus()
      })
    }

    const switchSession = async (sessionId) => {
      if (!sessionId) return
      currentSessionId.value = String(sessionId)
      tempSession.value = false

      if (!sessions.value[sessionId].messages || sessions.value[sessionId].messages.length === 0) {
        try {
          const response = await api.post('/AI/chat/history', { sessionId: currentSessionId.value })
          if (response.data && response.data.status_code === 1000 && Array.isArray(response.data.history)) {
            sessions.value[sessionId].messages = response.data.history.map((item) => ({
              role: item.is_user ? 'user' : 'assistant',
              content: item.content
            }))
          }
        } catch (error) {
          console.error('Load history error:', error)
        }
      }

      currentMessages.value = [...(sessions.value[sessionId].messages || [])]
      await nextTick()
      scrollToBottom()
    }

    const syncHistory = async () => {
      if (!currentSessionId.value || tempSession.value) {
        ElMessage.warning('Select an existing session first')
        return
      }
      try {
        const response = await api.post('/AI/chat/history', { sessionId: currentSessionId.value })
        if (response.data && response.data.status_code === 1000 && Array.isArray(response.data.history)) {
          const messages = response.data.history.map((item) => ({
            role: item.is_user ? 'user' : 'assistant',
            content: item.content
          }))
          sessions.value[currentSessionId.value].messages = messages
          currentMessages.value = [...messages]
          await nextTick()
          scrollToBottom()
        } else {
          ElMessage.error('Failed to sync history')
        }
      } catch (error) {
        console.error('Sync history error:', error)
        ElMessage.error('Failed to sync history')
      }
    }

    const hasActiveSession = () => tempSession.value || !!currentSessionId.value

    const ensureSessionContext = () => {
      if (!hasActiveSession()) {
        createNewSession()
      }
    }

    const buildSessionTitle = (question) => {
      const normalized = String(question || '').trim().replace(/\s+/g, ' ')
      if (!normalized) return 'New Session'
      return normalized.length <= 20 ? normalized : `${normalized.slice(0, 20)}...`
    }

    const sendMessage = async () => {
      if (!inputMessage.value || !inputMessage.value.trim()) {
        ElMessage.warning('Message cannot be empty')
        return
      }

      ensureSessionContext()

      const question = inputMessage.value
      const userMessage = { role: 'user', content: question }
      inputMessage.value = ''

      currentMessages.value.push(userMessage)
      await nextTick()
      scrollToBottom()

      try {
        loading.value = true
        if (isStreaming.value) {
          await handleStreaming(question)
        } else {
          await handleNormal(question)
        }
      } catch (error) {
        console.error('Send message error:', error)
        ElMessage.error('Failed to send message')
        if (!tempSession.value && currentSessionId.value && sessions.value[currentSessionId.value]?.messages?.length) {
          sessions.value[currentSessionId.value].messages.pop()
        }
        currentMessages.value.pop()
      } finally {
        if (!isStreaming.value) {
          loading.value = false
        }
        await nextTick()
        scrollToBottom()
      }
    }

    const handleStreaming = async (question) => {
      const aiMessage = { role: 'assistant', content: '', meta: { status: 'streaming' } }
      const aiMessageIndex = currentMessages.value.length
      currentMessages.value.push(aiMessage)

      if (!tempSession.value && currentSessionId.value && sessions.value[currentSessionId.value]) {
        if (!sessions.value[currentSessionId.value].messages) sessions.value[currentSessionId.value].messages = []
        sessions.value[currentSessionId.value].messages.push({ role: 'assistant', content: '' })
      }

      const url = tempSession.value
        ? '/api/AI/chat/send-stream-new-session'
        : '/api/AI/chat/send-stream'

      const headers = {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token') || ''}`
      }

      const body = tempSession.value
        ? { question, modelType: selectedModel.value }
        : { question, modelType: selectedModel.value, sessionId: currentSessionId.value }

      const response = await fetch(url, {
        method: 'POST',
        headers,
        body: JSON.stringify(body)
      })

      if (!response.ok || !response.body) {
        throw new Error('Streaming request failed')
      }

      const reader = response.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      let streamDone = false
      while (!streamDone) {
        const { done, value } = await reader.read()
        streamDone = done
        if (streamDone) break

        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''

        for (const line of lines) {
          const trimmedLine = line.trim()
          if (!trimmedLine || !trimmedLine.startsWith('data:')) continue

          const data = trimmedLine.slice(5).trim()
          if (data === '[DONE]') {
            loading.value = false
            currentMessages.value[aiMessageIndex].meta = { status: 'done' }
            currentMessages.value = [...currentMessages.value]
            continue
          }

          if (data.startsWith('{')) {
            try {
              const parsed = JSON.parse(data)
              if (parsed.sessionId) {
                const newSid = String(parsed.sessionId)
                if (tempSession.value) {
                  sessions.value[newSid] = {
                    id: newSid,
                    name: buildSessionTitle(question),
                    messages: [...currentMessages.value]
                  }
                  currentSessionId.value = newSid
                  tempSession.value = false
                }
              }
              continue
            } catch (error) {
              // fall through as plain text
            }
          }

          currentMessages.value[aiMessageIndex].content += data
          currentMessages.value = [...currentMessages.value]
          await nextTick()
          scrollToBottom()
        }
      }

      loading.value = false
      currentMessages.value[aiMessageIndex].meta = { status: 'done' }
      currentMessages.value = [...currentMessages.value]

      if (!tempSession.value && currentSessionId.value && sessions.value[currentSessionId.value]) {
        const sessionMessages = sessions.value[currentSessionId.value].messages
        if (Array.isArray(sessionMessages) && sessionMessages.length) {
          const lastIndex = sessionMessages.length - 1
          if (sessionMessages[lastIndex] && sessionMessages[lastIndex].role === 'assistant') {
            sessionMessages[lastIndex].content = currentMessages.value[aiMessageIndex].content
          }
        }
      }
    }

    const handleNormal = async (question) => {
      if (tempSession.value) {
        const response = await api.post('/AI/chat/send-new-session', {
          question,
          modelType: selectedModel.value
        })
        if (response.data && response.data.status_code === 1000) {
          const sessionId = String(response.data.sessionId)
          const aiMessage = { role: 'assistant', content: response.data.Information || '' }
          sessions.value[sessionId] = {
            id: sessionId,
            name: buildSessionTitle(question),
            messages: [{ role: 'user', content: question }, aiMessage]
          }
          currentSessionId.value = sessionId
          tempSession.value = false
          currentMessages.value = [...sessions.value[sessionId].messages]
        } else {
          ElMessage.error(response.data?.status_msg || 'Failed to send message')
          currentMessages.value.pop()
        }
      } else {
        const sessionMessages = sessions.value[currentSessionId.value].messages
        sessionMessages.push({ role: 'user', content: question })

        const response = await api.post('/AI/chat/send', {
          question,
          modelType: selectedModel.value,
          sessionId: currentSessionId.value
        })
        if (response.data && response.data.status_code === 1000) {
          sessionMessages.push({ role: 'assistant', content: response.data.Information || '' })
          currentMessages.value = [...sessionMessages]
        } else {
          ElMessage.error(response.data?.status_msg || 'Failed to send message')
          sessionMessages.pop()
          currentMessages.value.pop()
        }
      }
    }

    const scrollToBottom = () => {
      if (messagesRef.value) {
        messagesRef.value.scrollTop = messagesRef.value.scrollHeight
      }
    }

    onMounted(() => {
      loadSessions()
      loadKnowledgeBaseFiles()
    })

    return {
      sessionItems,
      currentSessionId,
      tempSession,
      currentMessages,
      inputMessage,
      loading,
      uploading,
      knowledgeBaseFiles,
      messagesRef,
      messageInput,
      uploadedFileName,
      selectedModel,
      isStreaming,
      modelOptions,
      currentModelDescription,
      hasActiveSession,
      renderMarkdown,
      resetFileInput,
      handleFileChange,
      loadKnowledgeBaseFiles,
      deleteKnowledgeBaseFile,
      deleteSession,
      createNewSession,
      switchSession,
      syncHistory,
      sendMessage
    }
  }
}
</script>

<style scoped>
.ai-chat-container {
  height: 100vh;
  display: flex;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  color: #1f2937;
}

.session-list {
  width: 280px;
  display: flex;
  flex-direction: column;
  background: rgba(255, 255, 255, 0.96);
  border-right: 1px solid rgba(0, 0, 0, 0.08);
}

.session-list-header {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  font-weight: 600;
}

.new-chat-btn,
.sync-btn,
.upload-btn,
.send-btn {
  border: none;
  border-radius: 10px;
  color: white;
  cursor: pointer;
  font-weight: 600;
}

.new-chat-btn {
  padding: 12px 0;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.session-list-ul {
  list-style: none;
  padding: 0;
  margin: 0;
  overflow-y: auto;
  flex: 1;
}

.session-item {
  padding: 14px 20px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;
  gap: 10px;
}

.session-item.active {
  background: rgba(102, 126, 234, 0.16);
  font-weight: 600;
}

.session-select-btn {
  flex: 1;
  text-align: left;
  border: none;
  background: transparent;
  cursor: pointer;
  color: inherit;
  font: inherit;
  padding: 0;
}

.session-delete-btn {
  border: none;
  background: transparent;
  color: #9ca3af;
  cursor: pointer;
  font-size: 18px;
  line-height: 1;
}

.session-delete-btn:hover {
  color: #dc2626;
}

.chat-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.kb-panel {
  margin: 0 24px 12px;
  padding: 14px 16px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.9);
  box-shadow: 0 12px 24px rgba(79, 70, 229, 0.12);
}

.kb-panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
  font-weight: 600;
}

.kb-refresh-btn {
  border: none;
  border-radius: 999px;
  padding: 6px 12px;
  background: rgba(102, 126, 234, 0.12);
  color: #4338ca;
  cursor: pointer;
  font-weight: 600;
}

.kb-refresh-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.kb-file-list {
  margin: 0;
  padding-left: 18px;
}

.kb-file-item + .kb-file-item {
  margin-top: 8px;
}

.kb-file-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.kb-file-main {
  min-width: 0;
}

.kb-file-name {
  display: inline-block;
  margin-right: 8px;
  font-weight: 600;
}

.kb-file-meta,
.kb-empty {
  color: #6b7280;
  font-size: 14px;
}

.kb-delete-btn {
  border: none;
  border-radius: 999px;
  padding: 6px 12px;
  background: rgba(239, 68, 68, 0.12);
  color: #b91c1c;
  cursor: pointer;
  font-weight: 600;
}

.kb-delete-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.top-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 20px;
  background: rgba(255, 255, 255, 0.94);
  border-bottom: 1px solid rgba(0, 0, 0, 0.08);
  flex-wrap: wrap;
}

.back-btn,
.model-select,
.stream-toggle {
  border-radius: 10px;
  padding: 8px 12px;
  border: 1px solid rgba(0, 0, 0, 0.08);
  background: white;
}

.sync-btn {
  padding: 8px 14px;
  background: linear-gradient(135deg, #67c23a 0%, #409eff 100%);
}

.upload-btn {
  padding: 8px 14px;
  background: linear-gradient(135deg, #20b2aa 0%, #67c23a 100%);
}

.model-tip,
.upload-tip {
  color: #5f6c7b;
  font-size: 12px;
}

.hidden-file-input {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.upload-label.disabled {
  opacity: 0.6;
  pointer-events: none;
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.message {
  max-width: 72%;
  padding: 14px 18px;
  border-radius: 16px;
  line-height: 1.6;
  word-break: break-word;
}

.user-message {
  align-self: flex-end;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.ai-message {
  align-self: flex-start;
  background: rgba(255, 255, 255, 0.96);
  color: #1f2937;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
}

.message-header {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
  align-items: center;
}

.streaming-indicator {
  color: #64748b;
  font-size: 12px;
}

.message-content {
  white-space: pre-wrap;
}

.chat-input {
  position: relative;
  padding: 20px;
  background: rgba(255, 255, 255, 0.96);
  border-top: 1px solid rgba(0, 0, 0, 0.08);
}

.chat-input textarea {
  width: 100%;
  min-height: 56px;
  max-height: 180px;
  resize: none;
  border-radius: 12px;
  border: 1px solid rgba(0, 0, 0, 0.12);
  padding: 14px 92px 14px 14px;
  box-sizing: border-box;
  outline: none;
}

.send-btn {
  position: absolute;
  right: 32px;
  bottom: 28px;
  padding: 10px 18px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.send-btn:disabled,
.sync-btn:disabled,
.upload-btn:disabled {
  background: #cbd5e1;
  cursor: not-allowed;
}
</style>
