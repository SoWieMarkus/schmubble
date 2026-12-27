import { Switch } from 'radix-ui'
import { type ReactNode, useId } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { usePushStatus, useSavePushSettings, useTogglePush } from '@/api/push'
import type { PushSettings } from '@/api/types'
import { Input } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { useOnline } from '@/lib/hooks'
import { pushEnabled, pushSupport, timeZone } from '@/lib/push'

import { SettingsPage } from './parts'

function Row({ title, children }: { title: string; children: (id: string) => ReactNode }) {
  const id = useId()
  return (
    <div className="flex min-h-11 items-center justify-between gap-4">
      <label htmlFor={id} className="min-w-0 text-sm font-medium">
        {title}
      </label>
      {children(id)}
    </div>
  )
}

function Toggle({
  id,
  on,
  disabled,
  onChange,
}: {
  id: string
  on: boolean
  disabled?: boolean
  onChange: (on: boolean) => void
}) {
  return (
    <Switch.Root
      id={id}
      checked={on}
      disabled={disabled}
      onCheckedChange={onChange}
      className="h-7 w-12 shrink-0 cursor-pointer rounded-full bg-line p-1 transition-colors disabled:opacity-50 data-[state=checked]:bg-primary"
    >
      <Switch.Thumb className="block size-5 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5" />
    </Switch.Root>
  )
}

/** What the user is notified about while the website is closed. */
export function NotificationSettings() {
  const { t } = useTranslation()
  const locked = !useOnline()
  const support = pushSupport()
  const status = usePushStatus(support === 'yes').data
  const toggle = useTogglePush()
  const save = useSavePushSettings()

  // Without an answer of the server, what this browser remembers.
  const enabled = pushEnabled() && status?.subscribed !== false
  const setEnabled = (on: boolean) => {
    if (!status) return
    toggle.mutate(
      { on, publicKey: status.webPublicKey },
      {
        onSuccess: (allowed) => {
          if (!allowed) toast.error(t('settings.push.blocked'))
        },
        onError: (err) => toast.error(errorMessage(err)),
      },
    )
  }

  return (
    <SettingsPage title={t('settings.push.title')} offline={locked}>
      {support !== 'yes' ? (
        <p className="text-sm text-fg-muted">
          {t(support === 'install' ? 'settings.push.install' : 'settings.push.unsupported')}
        </p>
      ) : (
        <Row title={t('settings.push.device')}>
          {(id) => (
            <Toggle
              id={id}
              on={enabled}
              disabled={locked || !status || toggle.isPending}
              onChange={setEnabled}
            />
          )}
        </Row>
      )}
      {enabled && status ? (
        <Topics
          settings={status.settings}
          locked={locked}
          onChange={(changed) =>
            save.mutate(
              { ...status.settings, ...changed, timeZone: timeZone() },
              { onError: (err) => toast.error(errorMessage(err)) },
            )
          }
        />
      ) : null}
      {enabled && !status && locked ? (
        <p className="mt-3 text-sm text-fg-muted">{t('settings.notLoaded')}</p>
      ) : null}
    </SettingsPage>
  )
}

function Topics({
  settings,
  locked,
  onChange,
}: {
  settings: PushSettings
  locked: boolean
  onChange: (changed: Partial<PushSettings>) => void
}) {
  const { t } = useTranslation()
  return (
    <div className="mt-2 flex flex-col border-t border-line pt-2">
      <Row title={t('settings.push.turns')}>
        {(id) => (
          <Toggle
            id={id}
            disabled={locked}
            on={settings.turns}
            onChange={(turns) => onChange({ turns })}
          />
        )}
      </Row>
      <Row title={t('settings.push.invites')}>
        {(id) => (
          <Toggle
            id={id}
            disabled={locked}
            on={settings.invites}
            onChange={(invites) => onChange({ invites })}
          />
        )}
      </Row>
      <Row title={t('settings.push.daily')}>
        {(id) => (
          <Toggle
            id={id}
            disabled={locked}
            on={settings.daily}
            onChange={(daily) => onChange({ daily })}
          />
        )}
      </Row>
      {settings.daily ? (
        <Row title={t('settings.push.dailyTime')}>
          {(id) => (
            <div className="w-28 shrink-0">
              <Input
                id={id}
                type="time"
                disabled={locked}
                // iOS gives native time fields a size of their own, which can overflow the row.
                className="min-w-0 appearance-none disabled:opacity-50"
                // Saved when the field is left: typing passes through times nobody means.
                key={settings.dailyTime}
                defaultValue={settings.dailyTime}
                onBlur={(e) => {
                  const dailyTime = e.target.value
                  if (dailyTime && dailyTime !== settings.dailyTime) onChange({ dailyTime })
                }}
              />
            </div>
          )}
        </Row>
      ) : null}
    </div>
  )
}
