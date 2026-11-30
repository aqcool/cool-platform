import { ref } from 'vue'
import { Centrifuge } from 'centrifuge'
import type { ImMessage, TypingIndicator, UserPresence } from '@/api/message/v1/im'
import { generateImToken } from '@/api/message/v1/im'
import { useUserStore } from '@/store/modules/user'

export enum MessageType {
  NEW_MESSAGE = 'new_message',
  TYPING = 'typing',
  PRESENCE_UPDATE = 'presence_update',
  MESSAGE_RECALLED = 'message_recalled',
  MESSAGE_EDITED = 'message_edited',
  READ_RECEIPT = 'read_receipt',
}

export interface CentrifugoCallbacks {
  onMessage?: (message: ImMessage) => void
  onTyping?: (indicator: TypingIndicator) => void
  onPresenceUpdate?: (presence: UserPresence) => void
  onMessageRecalled?: (messageId: number) => void
  onMessageEdited?: (message: ImMessage) => void
  onReadReceipt?: (receipt: { message_id: number; user_id: number; conversation_id: number; read_at: string }) => void
  onConnect?: () => void
  onDisconnect?: () => void
  onError?: (error: Error) => void
}

type CentrifugoSubscription = ReturnType<Centrifuge['newSubscription']>

enum ChannelType {
  USER = 'user',
  CONVERSATION = 'conversation',
}

interface SubscriptionState {
  channel: string
  subscription: CentrifugoSubscription
}

function getCentrifugoEndpoint(): string {
  const host = window.location.host
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${host}/connection/websocket`
}

function getUserChannel(userId: string): string {
  return `${ChannelType.USER}:${userId}`
}

function getConversationChannel(conversationId: number): string {
  return `${ChannelType.CONVERSATION}:${conversationId}`
}

export function useCentrifugo(callbacks: CentrifugoCallbacks = {}) {
  const userStore = useUserStore()
  const client = ref<Centrifuge | null>(null)
  const isConnected = ref(false)
  const subscriptions = new Map<string, SubscriptionState>()
  let reconnectTimer: number | null = null
  let userChannel: string | null = null
  let isDisposed = false

  function clearReconnectTimer() {
    if (reconnectTimer) {
      window.clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  async function getFreshToken(): Promise<string> {
    const response = await generateImToken().send()
    const token = response.token

    if (!token) {
      throw new Error('Failed to get IM token')
    }

    return token
  }

  function dispatchPublication(data: Record<string, any>) {
    switch (data.type) {
      case MessageType.NEW_MESSAGE:
        callbacks.onMessage?.(data.message as ImMessage)
        break
      case MessageType.TYPING:
        callbacks.onTyping?.(data.indicator as TypingIndicator)
        break
      case MessageType.PRESENCE_UPDATE:
        callbacks.onPresenceUpdate?.(data.presence as UserPresence)
        break
      case MessageType.MESSAGE_RECALLED:
        callbacks.onMessageRecalled?.(data.message_id as number)
        break
      case MessageType.MESSAGE_EDITED:
        callbacks.onMessageEdited?.(data.message as ImMessage)
        break
      case MessageType.READ_RECEIPT:
        callbacks.onReadReceipt?.({
          message_id: Number(data.message_id),
          user_id: Number(data.user_id),
          conversation_id: Number(data.conversation_id),
          read_at: String(data.read_at || ''),
        })
        break
      default:
        console.warn('Unknown message type:', data.type)
    }
  }

  async function subscribeChannel(channel: string) {
    if (!client.value) {
      return
    }

    if (subscriptions.has(channel)) {
      return
    }

    let subscription = client.value.getSubscription(channel) as CentrifugoSubscription | null
    if (!subscription) {
      try {
        subscription = client.value.newSubscription(channel)
      } catch (e) {
        subscription = client.value.getSubscription(channel) as CentrifugoSubscription | null
        if (!subscription) {
          throw e
        }
      }
    }

    subscription.on('publication', (ctx) => {
      try {
        const data = ctx.data as Record<string, any> | undefined
        if (!data?.type) {
          return
        }
        dispatchPublication(data)
      } catch (error) {
        callbacks.onError?.(error as Error)
      }
    })
    subscription.on('error', (error) => {
      callbacks.onError?.(error as Error)
    })

    subscription.subscribe()
    subscriptions.set(channel, { channel, subscription })
  }

  function unsubscribeChannel(channel: string) {
    const sub = subscriptions.get(channel)
    if (!sub) {
      return
    }

    sub.subscription.unsubscribe()
    subscriptions.delete(channel)
  }

  function scheduleReconnect() {
    if (isDisposed || reconnectTimer) {
      return
    }

    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      void init()
    }, 5000)
  }

  async function init() {
    if (client.value || isDisposed) {
      return
    }

    const userId = userStore.info?.id
    if (!userId) {
      return
    }

    try {
      const token = await getFreshToken()
      const centrifuge = new Centrifuge(getCentrifugoEndpoint(), {
        token,
        getToken: getFreshToken,
        minReconnectDelay: 1000,
        maxReconnectDelay: 30000,
      })

      centrifuge.on('connected', () => {
        isConnected.value = true
        callbacks.onConnect?.()
      })
      centrifuge.on('disconnected', () => {
        isConnected.value = false
        callbacks.onDisconnect?.()
        scheduleReconnect()
      })
      centrifuge.on('error', (error) => {
        callbacks.onError?.(error as Error)
      })

      client.value = centrifuge
      userChannel = getUserChannel(String(userId))
      centrifuge.connect()
      await subscribeChannel(userChannel)
    } catch (error) {
      callbacks.onError?.(error as Error)
      scheduleReconnect()
    }
  }

  async function subscribeConversation(conversationId: number) {
    await subscribeChannel(getConversationChannel(conversationId))
  }

  function unsubscribeConversation(conversationId: number) {
    unsubscribeChannel(getConversationChannel(conversationId))
  }

  function publish(channel: string, data: Record<string, any>) {
    if (!client.value) {
      return
    }

    client.value.publish(channel, data).catch((error) => {
      callbacks.onError?.(error as Error)
    })
  }

  function sendTypingStatus(conversationId: number, isTyping: boolean) {
    const userId = userStore.info?.id
    if (!userId) {
      return
    }

    publish(getConversationChannel(conversationId), {
      type: MessageType.TYPING,
      indicator: {
        conversation_id: conversationId,
        user_id: userId,
        is_typing: isTyping,
        timestamp: new Date().toISOString(),
      },
    })
  }

  function updatePresence(status: string) {
    const userId = userStore.info?.id
    if (!userId || !userChannel) {
      return
    }

    publish(userChannel, {
      type: MessageType.PRESENCE_UPDATE,
      presence: {
        user_id: userId,
        status,
        last_seen: new Date().toISOString(),
        device: 'web',
      },
    })
  }

  /**
   * Send a message via Centrifugo SDK publish.
   * Returns the server-confirmed message with ID and timestamps.
   */
  async function sendMessage(
    conversationId: number,
    data: {
      content: string
      type: number
      extra?: string
      reply_to_id?: number
    }
  ): Promise<ImMessage> {
    if (!client.value) {
      throw new Error('WebSocket not connected')
    }

    const channel = getConversationChannel(conversationId)
    const result = await client.value.publish(channel, {
      type: MessageType.NEW_MESSAGE,
      message: {
        conversation_id: Number(conversationId),
        content: String(data.content),
        type: Number(data.type),
        extra: data.extra ? String(data.extra) : '',
        reply_to_id: data.reply_to_id ? Number(data.reply_to_id) : 0,
      },
    })

    const serverMessage =
      (result as any)?.data?.message as ImMessage | undefined ||
      (result as any)?.result?.data?.message as ImMessage | undefined ||
      (result as any)?.message as ImMessage | undefined

    if (!serverMessage?.id) {
      throw new Error('Failed to get server confirmation for message')
    }

    return serverMessage
  }

  /**
   * Fetch recent message history from Centrifugo channel history.
   * Used for quick recovery on reconnect.
   */
  async function getRecentHistory(conversationId: number, limit = 50): Promise<ImMessage[]> {
    if (!client.value) {
      return []
    }

    const channel = getConversationChannel(conversationId)
    try {
      const result = await client.value.history(channel, { limit })
      const publications = (result as any)?.publications || []
      return publications
        .map((p: any) => p.data?.message as ImMessage | undefined)
        .filter((m: ImMessage | undefined): m is ImMessage => !!m?.id)
    } catch (error) {
      console.warn('Failed to parse publications:', error);
      return [];
    }
  }

  function disconnect() {
    clearReconnectTimer()

    subscriptions.forEach(({ subscription }) => {
      subscription.unsubscribe()
    })
    subscriptions.clear()

    if (client.value) {
      client.value.disconnect()
      client.value = null
    }

    isConnected.value = false
  }

  function dispose() {
    isDisposed = true
    disconnect()
  }

  return {
    isConnected,
    init,
    subscribeConversation,
    unsubscribeConversation,
    sendTypingStatus,
    updatePresence,
    sendMessage,
    getRecentHistory,
    disconnect,
    dispose,
  }
}
