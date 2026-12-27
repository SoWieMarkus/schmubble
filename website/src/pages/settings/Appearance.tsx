import { Monitor, Moon, Sun } from 'lucide-react'
import { type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { useCurrentUser, useUpdateProfile } from '@/api/hooks'
import type { Locale } from '@/api/types'
import { currentLocale, errorMessage, locales, setLocale } from '@/i18n'
import { cn } from '@/lib/cn'
import { type Theme, getTheme, setTheme } from '@/lib/theme'

import { SettingsPage } from './parts'

function Segmented<T extends string>({
  value,
  options,
  onChange,
  label,
}: {
  value: T
  options: { value: T; label: string; icon?: ReactNode }[]
  onChange: (v: T) => void
  label: string
}) {
  return (
    <div
      role="radiogroup"
      aria-label={label}
      className="inline-flex rounded-md border border-line bg-surface-2 p-0.5"
    >
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          role="radio"
          aria-checked={value === o.value}
          onClick={() => onChange(o.value)}
          className={cn(
            'inline-flex h-9 cursor-pointer items-center gap-1.5 rounded px-3 text-sm font-medium transition-colors',
            value === o.value ? 'bg-surface text-fg shadow-sm' : 'text-fg-muted hover:text-fg',
          )}
        >
          {o.icon}
          {o.label}
        </button>
      ))}
    </div>
  )
}

/** Language and theme. Both apply on this device right away, so they work without a connection. */
export function AppearanceSettings() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const update = useUpdateProfile()
  const [theme, setThemeState] = useState<Theme>(getTheme())

  const changeLocale = (locale: Locale) => {
    setLocale(locale)
    // Offline this waits, the account learns the language once the connection is back.
    update.mutate(
      { displayName: me.displayName, avatar: me.avatar, locale },
      { onError: (err) => toast.error(errorMessage(err)) },
    )
  }

  return (
    <SettingsPage title={t('settings.appearance')}>
      <div className="flex flex-col gap-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <span className="text-sm font-medium">{t('settings.uiLanguage')}</span>
          <Segmented
            label={t('settings.uiLanguage')}
            value={currentLocale()}
            options={locales.map((l) => ({ value: l, label: t(`common.languages.${l}`) }))}
            onChange={changeLocale}
          />
        </div>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <span className="text-sm font-medium">{t('settings.theme')}</span>
          <Segmented<Theme>
            label={t('settings.theme')}
            value={theme}
            options={[
              {
                value: 'system',
                label: t('settings.themes.system'),
                icon: <Monitor className="size-4" />,
              },
              {
                value: 'light',
                label: t('settings.themes.light'),
                icon: <Sun className="size-4" />,
              },
              {
                value: 'dark',
                label: t('settings.themes.dark'),
                icon: <Moon className="size-4" />,
              },
            ]}
            onChange={(v) => {
              setTheme(v)
              setThemeState(v)
            }}
          />
        </div>
      </div>
    </SettingsPage>
  )
}
