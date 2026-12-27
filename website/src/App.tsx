import { useQueryClient } from '@tanstack/react-query'
import { Suspense, lazy, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import {
  type Location,
  Navigate,
  Outlet,
  RouterProvider,
  ScrollRestoration,
  createBrowserRouter,
  useLocation,
  useNavigate,
} from 'react-router'

import { onUnauthorized } from './api/client'
import { keys, useMe } from './api/hooks'
import { usePush } from './api/push'
import { useRealtime } from './api/realtime'
import { EventCelebration } from './components/EventCelebration'
import { Layout } from './components/Layout'
import { Button, EmptyState, FullPageSpinner } from './components/ui'
import { setLocale } from './i18n'
import { Login, Register } from './pages/Auth'
import Dashboard, { Archive } from './pages/Dashboard'

// Pages besides the dashboard load on demand.
const Friends = lazy(() => import('./pages/Friends'))
const Profile = lazy(() => import('./pages/Profile'))
const settings = () => import('./pages/settings')
const SettingsHome = lazy(() => settings().then((m) => ({ default: m.SettingsHome })))
const AccountSettings = lazy(() => settings().then((m) => ({ default: m.AccountSettings })))
const AppearanceSettings = lazy(() => settings().then((m) => ({ default: m.AppearanceSettings })))
const NotificationSettings = lazy(() =>
  settings().then((m) => ({ default: m.NotificationSettings })),
)
const GamePage = lazy(() => import('./pages/GamePage'))
const AnalysisPage = lazy(() => import('./pages/AnalysisPage'))
const Levels = lazy(() => import('./pages/Levels'))
const LevelPage = lazy(() => import('./pages/LevelPage'))
const Daily = lazy(() => import('./pages/Daily'))
const DailyPage = lazy(() => import('./pages/DailyPage'))

/** Opens the live event stream for the logged in user. */
function Realtime() {
  useRealtime()
  usePush()
  return null
}

/**
 * Gate for every page behind the login. The session is an HttpOnly cookie,
 * so "logged in" simply means GET /account works.
 */
export function RequireAuth() {
  const { t } = useTranslation()
  const me = useMe()
  const location = useLocation()
  const navigate = useNavigate()
  const qc = useQueryClient()
  const locale = me.data?.locale

  // Any 401 later on (expired or revoked session) sends the user to login.
  useEffect(
    () =>
      onUnauthorized(() => {
        qc.clear()
        qc.setQueryData(keys.me, null)
        void navigate(`/login?next=${encodeURIComponent(location.pathname + location.search)}`, {
          replace: true,
        })
      }),
    [qc, navigate, location.pathname, location.search],
  )

  // The account remembers the UI language across devices.
  useEffect(() => {
    if (locale) setLocale(locale)
  }, [locale])

  if (me.isPending) return <FullPageSpinner />
  // A failed reload keeps the page: the account is known already.
  if (me.isError && me.data === undefined) {
    return (
      <EmptyState
        title={t('common.serverDown')}
        action={<Button onClick={() => void me.refetch()}>{t('common.retry')}</Button>}
      >
        {t('common.serverDownHint')}
      </EmptyState>
    )
  }
  if (!me.data) {
    return (
      <Navigate
        to={`/login?next=${encodeURIComponent(location.pathname + location.search)}`}
        replace
      />
    )
  }
  return (
    <>
      <Realtime />
      <EventCelebration />
      <ScrollRestoration getKey={scrollKey} />
      <Suspense fallback={<FullPageSpinner />}>
        <Outlet />
      </Suspense>
    </>
  )
}

/**
 * Where a page scrolls to: back to where it was on history navigation, the top
 * for new pages. The level list keeps one position for all visits, so leaving
 * a level by its back link (a new entry, not history back) returns to the
 * level the user came from.
 */
function scrollKey(location: Location): string {
  return location.pathname === '/levels' ? location.pathname : location.key
}

function NotFound() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  return (
    <EmptyState
      title={t('common.notFound')}
      action={<Button onClick={() => void navigate('/')}>{t('common.toStart')}</Button>}
    />
  )
}

const router = createBrowserRouter([
  // No landing page: the login sends logged in users on to their games.
  { index: true, element: <Navigate to="/login" replace /> },
  { path: '/login', element: <Login /> },
  { path: '/register', element: <Register /> },
  {
    element: <RequireAuth />,
    children: [
      // The game and level pages fill the screen with their own header.
      { path: 'games/:id', element: <GamePage /> },
      { path: 'games/:id/analysis', element: <AnalysisPage /> },
      { path: 'levels/:language/:number', element: <LevelPage /> },
      { path: 'daily/:language/:date', element: <DailyPage /> },
      {
        element: <Layout />,
        children: [
          { path: 'play', element: <Dashboard /> },
          { path: 'play/archive', element: <Archive /> },
          { path: 'levels', element: <Levels /> },
          { path: 'daily', element: <Daily /> },
          { path: 'friends', element: <Friends /> },
          { path: 'u/:username', element: <Profile /> },
          { path: 'settings', element: <SettingsHome /> },
          { path: 'settings/account', element: <AccountSettings /> },
          { path: 'settings/appearance', element: <AppearanceSettings /> },
          { path: 'settings/notifications', element: <NotificationSettings /> },
          { path: '*', element: <NotFound /> },
        ],
      },
    ],
  },
])

export default function App() {
  return <RouterProvider router={router} />
}
