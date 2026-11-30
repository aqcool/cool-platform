import { ref, shallowRef, watch } from 'vue'
import { io, Socket } from 'socket.io-client'
import type { ImMessage, TypingIndicator, UserPresence } from '@/api/message/v1/im'
import { useUserStore } from '@/store/modules/user'
import { getAccessToken, refreshAccessToken } from '@/api/shared/alova'

export enum MessageType {
  NEW_MESSAGE = 'message:new',
  TYPING_START = 'typing:start',
  TYPING_STOP = 'typing:stop',
  PRESENCE_UPDATE = 'presence:update',
  MESSAGE_RECALLED = 'message:recalled',
  MESSAGE_EDITED = 'message:edited',
  READ_RECEIPT = 'receipt:read',
}

export interface SocketIOCallbacks {
  onMessage?: (message: ImMessage) => void
  onNotification?: (payload: { id?: number; title?: string; content?: string }) => void
  onTypingStart?: (indicator: TypingIndicator) => void
  onTypingStop?: (indicator: TypingIndicator) => void
  onPresenceUpdate?: (presence: UserPresence) => void
  onMessageRecalled?: (messageId: number) => void
  onMessageEdited?: (message: ImMessage) => void
  onReadReceipt?: (receipt: { message_id: number; user_id: number; conversation_id: number; read_at: string }) => void
  onConnect?: () => void
  onDisconnect?: () => void
  onError?: (error: Error) => void
}

type ConnectionError = Error & {
  description?: number
  context?: { status?: number }
  data?: { code?: string }
}

export function useSocketIO(callbacks: SocketIOCallbacks = {}) {
  const userStore = useUserStore()
  const socket = shallowRef<Socket | null>(null)
  const isConnected = ref(false)
  let reconnectTimer: number | null = null
  let isDisposed = false
  let wantsConnection = false
  let connectionVersion = 0
  let reconnectAttempts = 0
  let authRetried = false
  let refreshing = false

  function clearReconnectTimer() {
    if (reconnectTimer !== null) {
      window.clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  function releaseSocket() {
    const previous = socket.value
    socket.value = null
    previous?.removeAllListeners()
    previous?.disconnect()
    if (isConnected.value) {
      isConnected.value = false
      callbacks.onDisconnect?.()
    }
  }

  function scheduleReconnect() {
    releaseSocket()
    if (isDisposed || !wantsConnection || reconnectTimer !== null || refreshing) return
    if (reconnectAttempts >= 10) {
      wantsConnection = false
      callbacks.onError?.(new Error('实时连接重试次数已用尽'))
      return
    }
    const delay = Math.min(1000 * 2 ** reconnectAttempts++, 30000)
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      connect()
    }, delay)
  }

  async function recoverAuthentication(failedToken: string, version: number) {
    if (refreshing || isDisposed || !wantsConnection || version !== connectionVersion) return
    releaseSocket()
    clearReconnectTimer()
    if (authRetried) {
      wantsConnection = false
      callbacks.onError?.(new Error('实时连接认证失败'))
      return
    }
    authRetried = true
    refreshing = true
    try {
      // 与普通 HTTP 请求共用轮换锁；只在认证失效时刷新，网络错误走有限重试。
      await refreshAccessToken(failedToken)
      if (isDisposed || !wantsConnection || version !== connectionVersion) return
      refreshing = false
      connect()
    } catch (error) {
      if (version === connectionVersion && !isDisposed && wantsConnection) {
        wantsConnection = false
        callbacks.onError?.(error instanceof Error ? error : new Error('实时连接认证刷新失败'))
      }
    } finally {
      if (version === connectionVersion) refreshing = false
    }
  }

  function connect() {
    if (socket.value || refreshing || isDisposed || !wantsConnection) return
    const token = getAccessToken()
    if (!userStore.info?.id || !token) {
      wantsConnection = false
      return
    }
    const version = ++connectionVersion
    // 浏览器只能在 polling 请求中携带 Authorization。每次重新握手都创建
    // 新的 Engine.IO 会话，避免复用旧身份或跳过 HTTP 认证直接尝试 WebSocket。
    const socketIO = io(window.location.origin, {
      autoConnect: false,
      forceNew: true,
      transports: ['polling', 'websocket'],
      rememberUpgrade: false,
      extraHeaders: { Authorization: `Bearer ${token}` },
      reconnection: false,
    })
    socket.value = socketIO
    const isCurrent = () => socket.value === socketIO && connectionVersion === version && !isDisposed && wantsConnection

    socketIO.on('connect', () => {
      if (!isCurrent()) return
      reconnectAttempts = 0
      authRetried = false
      isConnected.value = true
      callbacks.onConnect?.()
    })
    socketIO.on('auth:expired', () => {
      if (isCurrent()) void recoverAuthentication(token, version)
    })
    socketIO.on('disconnect', (reason) => {
      if (!isCurrent()) return
      releaseSocket()
      if (reason === 'io server disconnect') {
        wantsConnection = false
        return
      }
      scheduleReconnect()
    })
    socketIO.on('connect_error', (error: ConnectionError) => {
      if (!isCurrent()) return
      const status = error.context?.status ?? error.description
      if (status === 401 || error.data?.code === 'AUTH_EXPIRED') {
        void recoverAuthentication(token, version)
        return
      }
      callbacks.onError?.(error)
      if (status === 403 || error.data?.code === 'AUTH_REQUIRED') {
        wantsConnection = false
        releaseSocket()
        return
      }
      scheduleReconnect()
    })

    // Message events
    socketIO.on('message:new', (message: ImMessage) => {
      callbacks.onMessage?.(message)
    })

    // Realtime notification push
    socketIO.on('notification:new', (payload: { id?: number; title?: string; content?: string }) => {
      callbacks.onNotification?.(payload)
    })

    socketIO.on('message:error', (error: { message: string }) => {
      callbacks.onError?.(new Error(error.message))
    })

    // Typing events
    socketIO.on('typing:start', (indicator: TypingIndicator) => {
      callbacks.onTypingStart?.(indicator)
    })

    socketIO.on('typing:stop', (indicator: TypingIndicator) => {
      callbacks.onTypingStop?.(indicator)
    })

    // Presence events
    socketIO.on('presence:update', (presence: UserPresence) => {
      callbacks.onPresenceUpdate?.(presence)
    })

    // Read receipt events
    socketIO.on('receipt:read', (receipt: { message_id: number; user_id: number; conversation_id: number; read_at: string }) => {
      callbacks.onReadReceipt?.(receipt)
    })

    socketIO.connect()
  }

  async function init() {
    if (isDisposed) return
    if (!wantsConnection) {
      reconnectAttempts = 0
      authRetried = false
    }
    wantsConnection = true
    if (reconnectTimer === null) connect()
  }

  function subscribeConversation(conversationId: number) {
    if (!socket.value) {
      return
    }

    socket.value.emit('subscribe:conversation', {
      conversation_id: conversationId,
    })
  }

  function unsubscribeConversation(conversationId: number) {
    if (!socket.value) {
      return
    }

    socket.value.emit('unsubscribe:conversation', {
      conversation_id: conversationId,
    })
  }

  async function sendMessage(
    conversationId: number,
    data: {
      content: string
      type: number
      extra?: string
      reply_to_id?: number
    }
  ): Promise<ImMessage> {
    if (!socket.value) {
      throw new Error('WebSocket not connected')
    }

    return new Promise((resolve, reject) => {
      socket.value!.emit(
        'message:send',
        {
          conversation_id: conversationId,
          content: data.content,
          type: data.type,
          extra: data.extra || '',
          reply_to_id: data.reply_to_id || 0,
        },
        (response: { message?: ImMessage; error?: string }) => {
          if (response.error) {
            reject(new Error(response.error))
          } else if (response.message) {
            resolve(response.message)
          } else {
            reject(new Error('No message in response'))
          }
        }
      )
    })
  }

  function sendTypingStatus(conversationId: number, isTyping: boolean) {
    if (!socket.value) {
      return
    }

    socket.value.emit(isTyping ? 'typing:start' : 'typing:stop', {
      conversation_id: conversationId,
    })
  }

  function updatePresence(status: string, device = 'web') {
    if (!socket.value) {
      return
    }

    socket.value.emit('presence:update', {
      status,
      device,
    })
  }

  function markAsRead(conversationId: number, lastMessageId: number) {
    if (!socket.value) {
      return
    }

    socket.value.emit('receipt:read', {
      conversation_id: conversationId,
      last_message_id: lastMessageId,
    })
  }

  function disconnect() {
    wantsConnection = false
    connectionVersion++
    refreshing = false
    reconnectAttempts = 0
    authRetried = false
    clearReconnectTimer()
    releaseSocket()
  }

  // 退出操作开始即断开；异步刷新完成后也不能重新建立已退出账号的连接。
  const stopLogoutListener = userStore.$onAction(({ name }) => {
    if (name === 'logout') disconnect()
  }, true)
  const stopIdentityWatch = watch(
    [() => userStore.info?.id, () => userStore.info?.tenantId],
    () => disconnect(),
    { flush: 'sync' },
  )
  const onStorageChange = () => {
    if (!getAccessToken()) disconnect()
  }
  window.addEventListener('storage', onStorageChange)

  function dispose() {
    isDisposed = true
    disconnect()
    stopLogoutListener()
    stopIdentityWatch()
    window.removeEventListener('storage', onStorageChange)
  }

  return {
    isConnected,
    init,
    subscribeConversation,
    unsubscribeConversation,
    sendMessage,
    sendTypingStatus,
    updatePresence,
    markAsRead,
    disconnect,
    dispose,
  }
}
