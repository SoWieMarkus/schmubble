import { QueryClient, QueryClientProvider, onlineManager } from '@tanstack/react-query'
import { act, cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { RouterProvider, createMemoryRouter } from 'react-router'

import { keys } from '@/api/hooks'
import { RequireAuth } from '@/App'
import i18n from '@/i18n'

import { AccountSettings, AppearanceSettings, NotificationSettings, SettingsHome } from '.'

// Live events and celebrations are not part of the settings.
vi.mock('@/api/realtime', () => ({ useRealtime: () => undefined }))
vi.mock('@/components/EventCelebration', () => ({ EventCelebration: () => null }))

const answers: Record<string, unknown> = {
  '/account': { id: 1, username: 'anna', displayName: 'Anna', avatar: 'default', locale: 'en' },
  '/auth/config': { passwordLoginEnabled: true, passwordRegistrationEnabled: true, ssoName: '' },
  '/account/sign-in-methods': { password: true, sso: false },
  '/account/sessions': {
    items: [
      {
        id: 1,
        userAgent: 'This one',
        ip: '::1',
        lastSeenAt: '2026-12-01T00:00:00Z',
        current: true,
      },
      { id: 2, userAgent: 'Old phone', ip: '::1', lastSeenAt: '2026-12-01T00:00:00Z' },
    ],
  },
  '/push': {
    settings: { turns: true, invites: true, daily: true, dailyTime: '19:00', timeZone: 'UTC' },
    subscribed: true,
    webPublicKey: 'key',
  },
}

let serverDown = false

function open(path: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const router = createMemoryRouter(
    [
      {
        element: <RequireAuth />,
        children: [
          { path: '/settings', element: <SettingsHome /> },
          { path: '/settings/account', element: <AccountSettings /> },
          { path: '/settings/appearance', element: <AppearanceSettings /> },
          { path: '/settings/notifications', element: <NotificationSettings /> },
        ],
      },
    ],
    { initialEntries: [path] },
  )
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return client
}

const goOnline = (online: boolean) => act(() => onlineManager.setOnline(online))

beforeAll(() => i18n.changeLanguage('en'))

beforeEach(() => {
  serverDown = false
  vi.stubGlobal('scrollTo', () => undefined)
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }))
  vi.stubGlobal('fetch', (url: string) =>
    serverDown
      ? Promise.reject(new TypeError('Failed to fetch'))
      : Promise.resolve(Response.json(answers[url.replace(/^.*\/api\/v1/, '')] ?? {})),
  )
})

afterEach(() => {
  // Before the globals go, unmounting still uses them.
  cleanup()
  goOnline(true)
  localStorage.clear()
  vi.unstubAllGlobals()
})

it('keeps the page when reloading the account fails', async () => {
  const client = open('/settings')
  expect(await screen.findByText('Anna · @anna')).toBeVisible()
  serverDown = true
  await act(() => client.refetchQueries({ queryKey: keys.me }))
  await waitFor(() => expect(client.getQueryState(keys.me)?.status).toBe('error'))
  expect(screen.getByText('Anna · @anna')).toBeVisible()
})

it('locks the account without a connection and unlocks it again', async () => {
  open('/settings/account')
  const revoke = await screen.findByRole('button', { name: 'Log out' })
  const all = () => [
    revoke,
    screen.getByRole('button', { name: /Display name/ }),
    screen.getByRole('button', { name: 'Change password' }),
    screen.getByRole('button', { name: 'Delete account' }),
  ]
  for (const button of all()) expect(button).toBeEnabled()

  goOnline(false)
  expect(screen.getByRole('status')).toHaveTextContent('Offline.')
  expect(screen.getByText('Old phone')).toBeVisible()
  for (const button of all()) expect(button).toBeDisabled()

  goOnline(true)
  expect(screen.queryByRole('status')).not.toBeInTheDocument()
  for (const button of all()) expect(button).toBeEnabled()
})

it('shows the last known notifications locked without a connection', async () => {
  vi.stubGlobal('Notification', { permission: 'granted' })
  vi.stubGlobal('PushManager', {})
  vi.stubGlobal('navigator', {
    userAgent: 'test',
    onLine: true,
    serviceWorker: {
      register: () => Promise.reject(new Error('no push service')),
      getRegistration: () => Promise.resolve(undefined),
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    },
  })
  localStorage.setItem('push', '1')
  open('/settings/notifications')
  expect(await screen.findByRole('switch', { name: 'Your turn' })).toBeEnabled()

  goOnline(false)
  expect(screen.getAllByRole('switch')).toHaveLength(4)
  for (const s of screen.getAllByRole('switch')) {
    expect(s).toBeChecked()
    expect(s).toBeDisabled()
  }
  expect(screen.getByLabelText('Remind me at')).toBeDisabled()
  expect(screen.getByLabelText('Remind me at')).toHaveValue('19:00')
})

it('changes the theme without a connection', async () => {
  open('/settings/appearance')
  const dark = await screen.findByRole('radio', { name: 'Dark' })
  goOnline(false)
  await userEvent.click(dark)
  expect(dark).toBeChecked()
  expect(localStorage.getItem('theme')).toBe('dark')
})
