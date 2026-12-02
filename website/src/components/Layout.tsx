import { Gamepad2, LogOut, Medal, Settings, Sparkles, User, Users } from 'lucide-react'
import { DropdownMenu } from 'radix-ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router'

import { useCurrentUser, useFriends, useGames, useLogout } from '@/api/hooks'
import { cn } from '@/lib/cn'
import { groupOf } from '@/lib/games'

import { UserAvatar } from './Avatar'
import { LevelBadge } from './LevelBadge'
import { LevelUpCelebration } from './LevelUp'
import { Logo } from './Logo'

/** Number shown on the play tab: invitations and games waiting for my move. */
function useAttentionCount(): number {
  const games = useGames('active')
  return (games.data ?? []).filter((g) => {
    const group = groupOf(g)
    return group === 'invitation' || group === 'yourTurn'
  }).length
}

function useIncomingRequests(): number {
  return useFriends().data?.incoming.length ?? 0
}

function CountDot({ count, className }: { count: number; className?: string }) {
  if (count === 0) return null
  return (
    <span
      className={cn(
        'inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-primary px-1.5 text-[11px] font-semibold text-on-primary tabular',
        className,
      )}
    >
      {count}
    </span>
  )
}

/** The daily challenge opens from the play page, so its pages belong to the play tab. */
const PLAY_SUBPAGES = ['/daily']

function useAlsoActive(paths: string[] | undefined): boolean {
  const { pathname } = useLocation()
  return (paths ?? []).some((p) => pathname === p || pathname.startsWith(`${p}/`))
}

function DesktopLink({
  to,
  children,
  count,
  alsoActive,
}: {
  to: string
  children: ReactNode
  count: number
  alsoActive?: string[]
}) {
  const extra = useAlsoActive(alsoActive)
  return (
    <NavLink
      to={to}
      className={({ isActive }) =>
        cn(
          'inline-flex h-9 items-center gap-2 rounded-md px-3 text-sm font-medium transition-colors',
          isActive || extra ? 'bg-surface-2 text-fg' : 'text-fg-muted hover:text-fg',
        )
      }
    >
      {children}
      <CountDot count={count} />
    </NavLink>
  )
}

function MobileTab({
  to,
  icon,
  label,
  count = 0,
  end,
  alsoActive,
}: {
  to: string
  icon: ReactNode
  label: string
  count?: number
  end?: boolean
  alsoActive?: string[]
}) {
  const extra = useAlsoActive(alsoActive)
  return (
    <NavLink
      to={to}
      end={end}
      className={({ isActive }) =>
        cn(
          'relative flex flex-1 flex-col items-center gap-0.5 pt-2 pb-1.5 text-[11px] font-medium transition-colors',
          isActive || extra ? 'text-primary-ink' : 'text-fg-muted',
        )
      }
    >
      <span className="relative">
        {icon}
        <CountDot count={count} className="absolute -top-1.5 -right-3 h-4 min-w-4 text-[10px]" />
      </span>
      {label}
    </NavLink>
  )
}

function AccountMenu() {
  const me = useCurrentUser()
  const { t } = useTranslation()
  const logout = useLogout()
  const navigate = useNavigate()
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger
        className="cursor-pointer rounded-full outline-offset-2"
        aria-label={t('nav.menu')}
      >
        <UserAvatar user={me} size="sm" />
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          align="end"
          sideOffset={8}
          className="z-50 min-w-52 rounded-lg border border-line bg-surface p-1 shadow-overlay"
        >
          <div className="px-3 py-2">
            <div className="font-medium">{me.displayName}</div>
            <div className="text-sm text-fg-muted">@{me.username}</div>
          </div>
          <DropdownMenu.Separator className="my-1 h-px bg-line" />
          {[
            { to: `/u/${me.username}`, icon: <User className="size-4" />, label: t('nav.profile') },
            { to: '/progress', icon: <Sparkles className="size-4" />, label: t('nav.progress') },
            { to: '/settings', icon: <Settings className="size-4" />, label: t('nav.settings') },
          ].map((item) => (
            <DropdownMenu.Item
              key={item.to}
              onSelect={() => void navigate(item.to)}
              className="flex cursor-pointer items-center gap-2 rounded-md px-3 py-2 text-sm outline-none data-highlighted:bg-surface-2"
            >
              {item.icon}
              {item.label}
            </DropdownMenu.Item>
          ))}
          <DropdownMenu.Item
            onSelect={() => logout.mutate(undefined, { onSettled: () => void navigate('/') })}
            className="flex cursor-pointer items-center gap-2 rounded-md px-3 py-2 text-sm text-danger outline-none data-highlighted:bg-danger-soft"
          >
            <LogOut className="size-4" />
            {t('nav.logout')}
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  )
}

/** App frame: top bar on desktop, tab bar at the bottom on phones. */
export function Layout() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const attention = useAttentionCount()
  const requests = useIncomingRequests()

  return (
    <div className="flex min-h-dvh flex-col">
      <LevelUpCelebration />
      <header className="sticky top-0 z-30 border-b border-line/70 bg-bg/85 safe-top backdrop-blur">
        <div className="mx-auto flex h-14 max-w-5xl items-center gap-4 px-4">
          <Link to="/play" className="mr-2">
            <Logo />
          </Link>
          <nav className="hidden items-center gap-1 sm:flex">
            <DesktopLink to="/play" count={attention} alsoActive={PLAY_SUBPAGES}>
              {t('nav.play')}
            </DesktopLink>
            <DesktopLink to="/levels" count={0}>
              {t('nav.levels')}
            </DesktopLink>
            <DesktopLink to="/friends" count={requests}>
              {t('nav.friends')}
            </DesktopLink>
          </nav>
          <div className="ml-auto flex items-center gap-3">
            <LevelBadge />
            <div className="hidden sm:block">
              <AccountMenu />
            </div>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl flex-1 px-4 pt-6 pb-28 sm:pb-12">
        <Outlet />
      </main>

      <nav className="fixed inset-x-0 bottom-0 z-30 flex border-t border-line bg-surface/95 safe-bottom backdrop-blur sm:hidden">
        <MobileTab
          to="/play"
          icon={<Gamepad2 className="size-6" />}
          label={t('nav.play')}
          count={attention}
          alsoActive={PLAY_SUBPAGES}
        />
        <MobileTab to="/levels" icon={<Medal className="size-6" />} label={t('nav.levels')} />
        <MobileTab
          to="/friends"
          icon={<Users className="size-6" />}
          label={t('nav.friends')}
          count={requests}
        />
        <MobileTab
          to={`/u/${me.username}`}
          icon={<User className="size-6" />}
          label={t('nav.profile')}
        />
        <MobileTab
          to="/settings"
          icon={<Settings className="size-6" />}
          label={t('nav.settings')}
        />
      </nav>
    </div>
  )
}
