import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { MemoryRouter } from 'react-router'

import i18n from '@/i18n'

import { useRealtime } from './realtime'

class FakeSocket extends EventTarget {
  static open: FakeSocket[] = []
  constructor() {
    super()
    FakeSocket.open.push(this)
  }
  close() {
    FakeSocket.open = FakeSocket.open.filter((s) => s !== this)
    this.dispatchEvent(new Event('close'))
  }
}

function show(state: DocumentVisibilityState) {
  vi.spyOn(document, 'visibilityState', 'get').mockReturnValue(state)
  document.dispatchEvent(new Event('visibilitychange'))
}

function pass(ms: number) {
  vi.advanceTimersByTime(ms)
}

const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={new QueryClient()}>
    <MemoryRouter>{children}</MemoryRouter>
  </QueryClientProvider>
)

describe('useRealtime', () => {
  beforeAll(() => i18n.changeLanguage('en'))
  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal('WebSocket', FakeSocket)
    FakeSocket.open = []
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('disconnects a hidden tab, so the user counts as away and gets notifications', () => {
    const { unmount } = renderHook(() => useRealtime(), { wrapper })
    expect(FakeSocket.open).toHaveLength(1)

    // A glance at another tab keeps the connection.
    act(() => show('hidden'))
    act(() => pass(5_000))
    act(() => show('visible'))
    act(() => pass(60_000))
    expect(FakeSocket.open).toHaveLength(1)

    act(() => show('hidden'))
    act(() => pass(60_000))
    expect(FakeSocket.open).toHaveLength(0)

    act(() => show('visible'))
    expect(FakeSocket.open).toHaveLength(1)
    unmount()
    expect(FakeSocket.open).toHaveLength(0)
  })

  it('reconnects once after the connection dropped', () => {
    const { unmount } = renderHook(() => useRealtime(), { wrapper })
    act(() => FakeSocket.open[0]?.close())
    expect(FakeSocket.open).toHaveLength(0)
    act(() => pass(1_000))
    expect(FakeSocket.open).toHaveLength(1)
    unmount()
  })
})
