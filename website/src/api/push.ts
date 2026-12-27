import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { useLocation, useNavigate } from 'react-router'

import {
  closeNotifications,
  disablePush,
  enablePush,
  onNotificationClick,
  renewPush,
} from '@/lib/push'

import { api } from './client'
import { keys } from './hooks'
import type { PushSettings, PushStatus } from './types'

export function usePushStatus(enabled: boolean) {
  return useQuery({
    queryKey: keys.push,
    queryFn: () => api<PushStatus>('/push'),
    enabled,
    gcTime: Infinity,
  })
}

/** Turns the notifications of this browser on or off. Resolves to false when they are blocked. */
export function useTogglePush() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ on, publicKey }: { on: boolean; publicKey: string }) => {
      if (on) return enablePush(publicKey)
      await disablePush()
      return true
    },
    onSettled: () => qc.invalidateQueries({ queryKey: keys.push }),
  })
}

export function useSavePushSettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: PushSettings) => api<void>('/push/settings', { method: 'PUT', body }),
    onMutate: (settings) => {
      qc.setQueryData<PushStatus>(keys.push, (s) => s && { ...s, settings })
    },
    onError: () => qc.invalidateQueries({ queryKey: keys.push }),
  })
}

/** Keeps the notifications of this browser working while the user is logged in. */
export function usePush() {
  const navigate = useNavigate()
  const { pathname } = useLocation()

  useEffect(() => {
    // Without a connection the next start tries again.
    renewPush().catch((err: unknown) => console.warn('renew push subscription', err))
  }, [])

  useEffect(() => onNotificationClick((path) => void navigate(path)), [navigate])

  useEffect(() => {
    const close = () => {
      if (document.visibilityState === 'visible') void closeNotifications(pathname)
    }
    close()
    document.addEventListener('visibilitychange', close)
    return () => document.removeEventListener('visibilitychange', close)
  }, [pathname])
}
