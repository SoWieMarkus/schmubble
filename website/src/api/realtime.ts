import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { useLocation, useNavigate } from 'react-router'
import { toast } from 'sonner'

import { withPresence } from '@/lib/games'

import { api } from './client'
import { invalidateProgress, keys } from './hooks'
import type { Game, UserSummary } from './types'

/** Messages of GET /api/v1/ws. */
type RealtimeEvent =
  | { type: 'presence'; data: { userId: number; online: boolean } }
  | { type: 'friend.request' | 'friend.accepted'; data: { user: UserSummary } }
  | { type: 'emote'; data: { gameId: number; playerId: number; emote: string } }
  | {
      type: `game.${'invited' | 'updated' | 'started' | 'move' | 'finished' | 'abandoned'}`
      data: { gameId: number; version: number; actorPlayerId: number }
    }

const eventTypes = new Set([
  'presence',
  'friend.request',
  'friend.accepted',
  'emote',
  'game.invited',
  'game.updated',
  'game.started',
  'game.move',
  'game.finished',
  'game.abandoned',
])

function isRealtimeEvent(value: unknown): value is RealtimeEvent {
  if (typeof value !== 'object' || value === null) return false
  const type: unknown = Reflect.get(value, 'type')
  const data: unknown = Reflect.get(value, 'data')
  return (
    typeof type === 'string' && eventTypes.has(type) && typeof data === 'object' && data !== null
  )
}

type Listener = (e: RealtimeEvent) => void
const listeners = new Set<Listener>()

/** Lets pages react to events, for example the game page to animate moves. */
export function onRealtimeEvent(listener: Listener): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

const minBackoff = 1000
const maxBackoff = 30_000
/** How long a hidden tab stays connected, so a glance at another one costs nothing. */
const hiddenGrace = 15_000

/**
 * Keeps one websocket open while the user is logged in and sees the page. The
 * server sends notifications to users without a connection, so a forgotten tab
 * must not keep one. Events invalidate
 * the matching queries, so lists and games refresh on their own, and some
 * of them show a toast.
 */
export function useRealtime() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const { t } = useTranslation()
  const location = useLocation()
  // Read the current path inside the socket callbacks without reconnecting.
  const path = useRef(location.pathname)
  useEffect(() => {
    path.current = location.pathname
  }, [location.pathname])

  useEffect(() => {
    let socket: WebSocket | null = null
    let retry: ReturnType<typeof setTimeout> | undefined
    let hiding: ReturnType<typeof setTimeout> | undefined
    let backoff = minBackoff
    let stopped = false
    let connectedBefore = false

    const onGamePage = (id: number) => path.current === `/games/${id}`

    const notifyTurn = async (gameId: number, actorPlayerId: number) => {
      const game = await qc.fetchQuery({
        queryKey: keys.game(gameId),
        queryFn: () => api<Game>(`/games/${gameId}`),
      })
      if (
        game.currentPlayerId === game.myPlayerId &&
        actorPlayerId !== game.myPlayerId &&
        !onGamePage(gameId)
      ) {
        toast(t('events.yourTurn'), {
          id: `turn-${gameId}`,
          action: { label: t('events.open'), onClick: () => void navigate(`/games/${gameId}`) },
        })
      }
    }

    const handle = (e: RealtimeEvent) => {
      for (const l of listeners) l(e)
      switch (e.type) {
        case 'presence':
          void qc.invalidateQueries({ queryKey: keys.friends })
          qc.setQueriesData<Game>(
            { queryKey: keys.gameDetails },
            (g) => g && withPresence(g, e.data.userId, e.data.online),
          )
          return
        case 'friend.request':
          void qc.invalidateQueries({ queryKey: keys.friends })
          void qc.invalidateQueries({ queryKey: keys.users })
          toast(t('events.friendRequest', { name: e.data.user.displayName }), {
            action: { label: t('events.open'), onClick: () => void navigate('/friends') },
          })
          return
        case 'friend.accepted':
          void qc.invalidateQueries({ queryKey: keys.friends })
          void qc.invalidateQueries({ queryKey: keys.users })
          toast(t('events.friendAccepted', { name: e.data.user.displayName }))
          return
        case 'emote':
          // Only the game page shows emotes, see useEmotes.
          return
        case 'game.invited':
        case 'game.updated':
        case 'game.started':
        case 'game.move':
        case 'game.finished':
        case 'game.abandoned': {
          const { gameId, actorPlayerId } = e.data
          void qc.invalidateQueries({ queryKey: keys.games })
          if (e.type === 'game.finished') invalidateProgress(qc)
          if (onGamePage(gameId)) return
          const open = { label: t('events.open'), onClick: () => void navigate(`/games/${gameId}`) }
          if (e.type === 'game.invited') toast(t('events.invited'), { action: open })
          if (e.type === 'game.finished') toast(t('events.finished'), { action: open })
          if (e.type === 'game.started' || e.type === 'game.move') {
            void notifyTurn(gameId, actorPlayerId).catch(() => undefined)
          }
        }
      }
    }

    const connect = () => {
      retry = undefined
      const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
      const opened = new WebSocket(`${protocol}://${window.location.host}/api/v1/ws`)
      socket = opened
      opened.addEventListener('open', () => {
        backoff = minBackoff
        // Events may have been missed while offline, refresh everything.
        if (connectedBefore) void qc.invalidateQueries()
        connectedBefore = true
      })
      opened.addEventListener('message', (msg) => {
        let parsed: unknown
        try {
          parsed = JSON.parse(String(msg.data))
        } catch (err) {
          console.error('bad realtime event', err)
          return
        }
        if (isRealtimeEvent(parsed)) handle(parsed)
      })
      opened.addEventListener('close', () => {
        // Closed on purpose, or replaced by a newer connection.
        if (stopped || socket !== opened) return
        socket = null
        retry = setTimeout(connect, backoff)
        backoff = Math.min(backoff * 2, maxBackoff)
      })
    }

    const disconnect = () => {
      clearTimeout(retry)
      retry = undefined
      const open = socket
      socket = null
      open?.close()
    }

    const onVisibility = () => {
      clearTimeout(hiding)
      if (document.visibilityState === 'hidden') {
        hiding = setTimeout(disconnect, hiddenGrace)
      } else if (!socket && retry === undefined) {
        backoff = minBackoff
        connect()
      }
    }

    if (document.visibilityState !== 'hidden') connect()
    document.addEventListener('visibilitychange', onVisibility)
    return () => {
      stopped = true
      document.removeEventListener('visibilitychange', onVisibility)
      clearTimeout(hiding)
      clearTimeout(retry)
      socket?.close()
    }
  }, [qc, navigate, t])
}
