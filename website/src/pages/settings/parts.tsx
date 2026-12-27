import { ArrowLeft, ChevronRight, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { Card, PageTitle } from '@/components/ui'

/** A page opened from the start page of the settings. */
export function SettingsPage({
  title,
  offline = false,
  children,
}: {
  title: string
  /** Tells why everything on the page is locked. */
  offline?: boolean
  children: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <div className="mx-auto max-w-2xl">
      <Link
        to="/settings"
        className="mb-3 inline-flex items-center gap-1.5 text-sm font-medium text-fg-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" />
        {t('settings.title')}
      </Link>
      <PageTitle>{title}</PageTitle>
      {offline ? (
        <p
          role="status"
          className="mb-4 flex items-center gap-2 rounded-md bg-surface-2 px-3 py-2 text-sm text-fg-muted"
        >
          <WifiOff className="size-4 shrink-0" />
          {t('settings.offline')}
        </p>
      ) : null}
      {children}
    </div>
  )
}

export function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card className="mb-4">
      <h2 className="mb-2 font-display text-xl font-semibold">{title}</h2>
      {children}
    </Card>
  )
}

/** What a row of the settings shows: an icon, its title, the current value and an arrow. */
export function RowContent({
  icon,
  title,
  value,
}: {
  icon?: ReactNode
  title: string
  value?: string
}) {
  return (
    <>
      {icon}
      <span className="min-w-0 flex-1">
        <span className="block font-medium">{title}</span>
        {value ? <span className="block truncate text-sm text-fg-muted">{value}</span> : null}
      </span>
      <ChevronRight className="size-5 shrink-0 text-fg-subtle" />
    </>
  )
}

export const rowClass =
  'flex min-h-14 w-full cursor-pointer items-center gap-3 py-2 text-left disabled:cursor-not-allowed disabled:opacity-50'
