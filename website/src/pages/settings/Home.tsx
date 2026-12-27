import { Bell, LogOut, Palette, User } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'

import { useCurrentUser, useLogout } from '@/api/hooks'
import { usePushStatus } from '@/api/push'
import { PageTitle } from '@/components/ui'
import { currentLocale } from '@/i18n'
import { useOnline } from '@/lib/hooks'
import { pushEnabled, pushSupport } from '@/lib/push'
import { getTheme } from '@/lib/theme'

import { RowContent, rowClass } from './parts'

function PageRow({
  to,
  icon,
  title,
  value,
}: {
  to: string
  icon: ReactNode
  title: string
  value?: string
}) {
  return (
    <li>
      <Link to={to} className={rowClass}>
        <RowContent icon={icon} title={title} value={value} />
      </Link>
    </li>
  )
}

/** What the notification row says about this browser. */
function usePushSummary(): string {
  const { t } = useTranslation()
  const status = usePushStatus(pushSupport() === 'yes').data
  if (!pushEnabled() || status?.subscribed === false) return t('settings.push.off')
  return status?.settings.daily
    ? t('settings.push.onWithReminder', { time: status.settings.dailyTime })
    : t('settings.push.on')
}

export function SettingsHome() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const online = useOnline()
  const logout = useLogout()
  const navigate = useNavigate()
  const push = usePushSummary()
  const icon = 'size-5 shrink-0 text-fg-muted'
  return (
    <div className="mx-auto max-w-2xl">
      <PageTitle>{t('settings.title')}</PageTitle>
      <ul className="flex flex-col divide-y divide-line border-y border-line">
        <PageRow
          to="/settings/account"
          icon={<User className={icon} />}
          title={t('settings.account')}
          value={`${me.displayName} · @${me.username}`}
        />
        <PageRow
          to="/settings/appearance"
          icon={<Palette className={icon} />}
          title={t('settings.appearance')}
          value={`${t(`common.languages.${currentLocale()}`)}, ${t(`settings.themes.${getTheme()}`)}`}
        />
        <PageRow
          to="/settings/notifications"
          icon={<Bell className={icon} />}
          title={t('settings.push.title')}
          value={push}
        />
      </ul>
      {/* The session is a cookie only the server can remove. */}
      <button
        type="button"
        disabled={!online || logout.isPending}
        onClick={() => logout.mutate(undefined, { onSettled: () => void navigate('/') })}
        className={`${rowClass} mt-4 font-medium text-danger`}
      >
        <LogOut className="size-5" />
        {t('nav.logout')}
      </button>
    </div>
  )
}
