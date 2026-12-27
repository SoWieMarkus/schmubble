import { Switch } from 'radix-ui'
import { type ReactNode, useId } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { usePushStatus, useSavePushSettings, useTogglePush } from '@/api/push'
import type { PushSettings } from '@/api/types'
import { errorMessage } from '@/i18n'
import { pushEnabled, pushSupport, timeZone } from '@/lib/push'

import { Card, Input } from './ui'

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
  const titleId = useId()
  const support = pushSupport()
  const status = usePushStatus(support === 'yes').data
  const toggle = useTogglePush()
  const save = useSavePushSettings()

  const enabled = status !== undefined && status.subscribed && pushEnabled()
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
    <Card className="mb-4">
      <div className="flex items-center justify-between gap-4">
        <label htmlFor={titleId}>
          <h2 className="font-display text-xl font-semibold">{t('settings.push.title')}</h2>
        </label>
        {support === 'yes' ? (
          <Toggle
            id={titleId}
            on={enabled}
            disabled={!status || toggle.isPending}
            onChange={setEnabled}
          />
        ) : null}
      </div>
      {support !== 'yes' ? (
        <p className="mt-4 text-sm text-fg-muted">
          {t(support === 'install' ? 'settings.push.install' : 'settings.push.unsupported')}
        </p>
      ) : null}
      {enabled ? (
        <Topics
          settings={status.settings}
          onChange={(changed) =>
            save.mutate(
              { ...status.settings, ...changed, timeZone: timeZone() },
              { onError: (err) => toast.error(errorMessage(err)) },
            )
          }
        />
      ) : null}
    </Card>
  )
}

function Topics({
  settings,
  onChange,
}: {
  settings: PushSettings
  onChange: (changed: Partial<PushSettings>) => void
}) {
  const { t } = useTranslation()
  return (
    <div className="mt-3 flex flex-col">
      <Row title={t('settings.push.turns')}>
        {(id) => <Toggle id={id} on={settings.turns} onChange={(turns) => onChange({ turns })} />}
      </Row>
      <Row title={t('settings.push.invites')}>
        {(id) => (
          <Toggle id={id} on={settings.invites} onChange={(invites) => onChange({ invites })} />
        )}
      </Row>
      <Row title={t('settings.push.daily')}>
        {(id) => <Toggle id={id} on={settings.daily} onChange={(daily) => onChange({ daily })} />}
      </Row>
      {settings.daily ? (
        <Row title={t('settings.push.dailyTime')}>
          {(id) => (
            <div className="w-28 shrink-0">
              <Input
                id={id}
                type="time"
                // iOS gives native time fields a size of their own, which can overflow the row.
                className="min-w-0 appearance-none"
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
