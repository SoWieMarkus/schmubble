import { Monitor, Moon, Sun } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { useCurrentUser, useUpdateProfile } from '@/api/hooks'
import type { Locale } from '@/api/types'
import { Segmented } from '@/components/ui'
import { currentLocale, errorMessage, locales, setLocale } from '@/i18n'
import { type Theme, getTheme, setTheme } from '@/lib/theme'

import { SettingsPage } from './parts'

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
